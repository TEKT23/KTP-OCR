import cv2
import numpy as np
import os
from paddleocr import PaddleOCR
from google import genai
from dotenv import load_dotenv

load_dotenv()

# Initialize PaddleOCR once (singleton)
_ocr_instance = None


def get_ocr():
    """Get or create PaddleOCR instance (lazy singleton)."""
    global _ocr_instance
    if _ocr_instance is None:
        _ocr_instance = PaddleOCR(
            lang="id",
            use_angle_cls=True,
            show_log=False,
            use_gpu=False,
            det_limit_side_len=2000,
            det_db_unclip_ratio=1.6,
        )
    return _ocr_instance


def preprocess_image(image_path: str) -> np.ndarray:
    """
    Read the image directly without applying destructive thresholding.
    Raw BGR/RGB images work best with PaddleOCR's deep learning models.
    Upscale the image if it is too small (width < 1200px) to prevent
    letters from bleeding together in low resolution.
    """
    img = cv2.imread(image_path)
    if img is None:
        raise ValueError(f"Could not read image: {image_path}")

    # Upscale low-res images slightly, but avoid massive scaling that causes artifacts.
    height, width = img.shape[:2]
    if width < 1200:
        scale = 1200 / width
        img = cv2.resize(img, None, fx=scale, fy=scale, interpolation=cv2.INTER_CUBIC)

    # Apply a mild sharpen filter.
    # CLAHE was too aggressive on KTP backgrounds, blending the pattern into the text.
    # A basic kernel enhances letter edges (fixes Q vs O) without destroying background spaces.
    kernel = np.array([[0, -1, 0],
                       [-1, 5, -1],
                       [0, -1, 0]])
    img = cv2.filter2D(img, -1, kernel)

    return img


def process_image(image_path: str) -> str:
    """
    Process image with PaddleOCR and return concatenated raw text.
    """
    # Preprocess
    preprocessed = preprocess_image(image_path)

    # Save preprocessed image temporarily for PaddleOCR
    import tempfile
    import os

    temp_path = os.path.join(tempfile.gettempdir(), "preprocessed_ocr.jpg")
    cv2.imwrite(temp_path, preprocessed)

    # Run OCR
    ocr = get_ocr()
    results = ocr.ocr(temp_path, cls=True)

    # Clean up
    if os.path.exists(temp_path):
        os.remove(temp_path)

    if not results or not results[0]:
        return ""

    # Concatenate all detected text lines
    text_lines = []
    for line in results[0]:
        if line and len(line) >= 2:
            text = line[1][0]  # (text, confidence)
            text_lines.append(text)

    raw_text = "\n".join(text_lines)

    # Extract structured JSON via Gemini
    json_data = llm_correct_text(raw_text)
    
    # Validate NIK (must be exactly 16 digits). Retry if invalid.
    json_data = validate_and_retry_nik(json_data, raw_text)
    
    return json_data


def llm_correct_text(raw_text: str) -> str:
    """
    Pass the raw OCR text through Gemini Flash to extract a structured JSON object.
    Bypasses rigid Regex matching by relying on the AI's spatial understanding of the KTP.
    """
    api_key = os.getenv("GEMINI_API_KEY")
    if not api_key:
        print("[WARNING] GEMINI_API_KEY not found in environment. Skipping AI correction.")
        return raw_text
        
    try:
        from google.genai import types
        client = genai.Client(api_key=api_key)
        
        prompt = (
            "You are an expert Indonesian KTP data extractor and text corrector.\n"
            "I will provide raw OCR text from a KTP. The OCR engine frequently merges words together by dropping spaces.\n\n"
            "YOUR MOST CRITICAL TASK: Split concatenated words back into their correct separate words.\n"
            "Common examples of merged text you MUST fix:\n"
            "- Names: 'MUHAMMADIKBAR' → 'MUHAMMAD IKBAR', 'SIDDIO' → 'SIDDIQ'\n"
            "- Cities: 'BANDAACEH' → 'BANDA ACEH', 'KOTABANDA' → 'KOTA BANDA'\n"
            "- Addresses: 'JLBELIBIS' → 'JL. BELIBIS', 'LRADAMNO' → 'LR. ADAM NO'\n"
            "- Villages: 'ATEUKPAHLAWAN' → 'ATEUK PAHLAWAN', 'LAMPINEUNG' → 'LAMPINEUNG'\n"
            "- Sub-districts: 'BAITURRAHMAN' stays as one word (it is a real sub-district name)\n\n"
            "ADDITIONAL RULES:\n"
            "1. Fix OCR character errors: 'Q'↔'O', 'I'↔'1', '0'↔'O', 'D'↔'0' in context.\n"
            "   - In names: digits should become letters (e.g. 'SIDD1O' → 'SIDDIQ').\n"
            "   - In NIK: letters should become digits (e.g. 'I17I' → '1171'). NIK must be exactly 16 digits.\n"
            "2. Dates: format as YYYY-MM-DD.\n"
            "3. Alamat: Include street name and number only. Exclude RT/RW (especially '000/000').\n"
            "4. kelurahan_desa: The village/gampong/kelurahan name (e.g. 'ATEUK PAHLAWAN').\n"
            "5. jenis_kelamin: Determine from the KTP text. 'LAKI-LAKI' for male, 'PEREMPUAN' for female.\n"
            "6. salutation: 'Tuan' if LAKI-LAKI, 'Nyonya' if PEREMPUAN.\n"
            "7. If a field is truly missing, return an empty string.\n\n"
            f"Raw OCR text:\n\n{raw_text}"
        )
        
        response = client.models.generate_content(
            model='gemini-2.5-flash',
            contents=prompt,
            config=types.GenerateContentConfig(
                response_mime_type="application/json",
                response_schema=types.Schema(
                    type=types.Type.OBJECT,
                    properties={
                        "salutation": types.Schema(type=types.Type.STRING, description="Tuan or Nyonya if detected, else empty"),
                        "nama": types.Schema(type=types.Type.STRING),
                        "tempat_lahir": types.Schema(type=types.Type.STRING, description="Place of birth"),
                        "tanggal_lahir": types.Schema(type=types.Type.STRING, description="Date of birth YYYY-MM-DD"),
                        "nik": types.Schema(type=types.Type.STRING, description="16 digit NIK"),
                        "alamat": types.Schema(type=types.Type.STRING, description="Street address only, omit RT/RW"),
                        "kelurahan_desa": types.Schema(type=types.Type.STRING, description="Kel/Desa or Gampong"),
                        "kecamatan": types.Schema(type=types.Type.STRING),
                        "kota_kab": types.Schema(type=types.Type.STRING),
                        "tipe_kota": types.Schema(type=types.Type.STRING, description="KOTA or KABUPATEN"),
                        "provinsi": types.Schema(type=types.Type.STRING),
                        "pekerjaan": types.Schema(type=types.Type.STRING),
                        "kewarganegaraan": types.Schema(type=types.Type.STRING, description="Warga Negara Indonesia or Warga Negara Asing"),
                        "jenis_kelamin": types.Schema(type=types.Type.STRING, description="LAKI-LAKI or PEREMPUAN")
                    },
                ),
                temperature=0.3,
            ),
        )
        
        if response and response.text:
            return response.text
        return "{}"
        
    except Exception as e:
        print(f"[ERROR] Failed to connect to Gemini AI or parse JSON: {e}")
        return "{}"


def validate_and_retry_nik(json_data: str, raw_text: str, max_retries: int = 2) -> str:
    """
    Validate that the extracted NIK is exactly 16 digits.
    If not, retry Gemini with a focused correction prompt.
    """
    import json as json_module
    
    for attempt in range(max_retries):
        try:
            data = json_module.loads(json_data.strip())
        except json_module.JSONDecodeError:
            return json_data
        
        nik = data.get("nik", "")
        # Strip any non-digit characters for validation
        nik_digits = ''.join(c for c in nik if c.isdigit())
        
        if len(nik_digits) == 16:
            # NIK is valid, update and return
            data["nik"] = nik_digits
            return json_module.dumps(data)
        
        # NIK is invalid — retry with a focused prompt
        print(f"[NIK VALIDATION] Attempt {attempt + 1}: NIK '{nik}' has {len(nik_digits)} digits (expected 16). Retrying...")
        
        api_key = os.getenv("GEMINI_API_KEY")
        if not api_key:
            return json_data
        
        try:
            from google.genai import types
            client = genai.Client(api_key=api_key)
            
            retry_prompt = (
                f"The following raw OCR text was extracted from an Indonesian KTP:\n\n{raw_text}\n\n"
                f"A previous extraction attempt returned NIK as '{nik}', which has {len(nik_digits)} digits. "
                f"A valid Indonesian NIK must be EXACTLY 16 digits.\n\n"
                "Please re-examine the raw text extremely carefully. Look for any digits that may have been:\n"
                "- Dropped entirely (especially leading digits like '1')\n"
                "- Misread as letters (I→1, O→0, l→1, D→0, B→8)\n"
                "- Merged with adjacent text\n\n"
                "Return the complete corrected JSON with the fixed 16-digit NIK."
            )
            
            response = client.models.generate_content(
                model='gemini-2.5-flash',
                contents=retry_prompt,
                config=types.GenerateContentConfig(
                    response_mime_type="application/json",
                    response_schema=types.Schema(
                        type=types.Type.OBJECT,
                        properties={
                            "salutation": types.Schema(type=types.Type.STRING),
                            "nama": types.Schema(type=types.Type.STRING),
                            "tempat_lahir": types.Schema(type=types.Type.STRING),
                            "tanggal_lahir": types.Schema(type=types.Type.STRING),
                            "nik": types.Schema(type=types.Type.STRING, description="MUST be exactly 16 digits"),
                            "alamat": types.Schema(type=types.Type.STRING),
                            "kelurahan_desa": types.Schema(type=types.Type.STRING),
                            "kecamatan": types.Schema(type=types.Type.STRING),
                            "kota_kab": types.Schema(type=types.Type.STRING),
                            "tipe_kota": types.Schema(type=types.Type.STRING),
                            "provinsi": types.Schema(type=types.Type.STRING),
                            "pekerjaan": types.Schema(type=types.Type.STRING),
                            "kewarganegaraan": types.Schema(type=types.Type.STRING),
                            "jenis_kelamin": types.Schema(type=types.Type.STRING)
                        },
                    ),
                    temperature=0.5,
                ),
            )
            
            if response and response.text:
                json_data = response.text
            else:
                return json_data
                
        except Exception as e:
            print(f"[ERROR] NIK retry failed: {e}")
            return json_data
    
    return json_data
