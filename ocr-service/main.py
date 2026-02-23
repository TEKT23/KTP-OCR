from fastapi import FastAPI, File, UploadFile, HTTPException
from fastapi.middleware.cors import CORSMiddleware
import shutil
import os
import tempfile
import uuid

from ocr_engine import process_image
from parser import parse_ktp_text

app = FastAPI(title="OCR Service", version="1.0.0")

# CORS
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)


@app.get("/health")
def health():
    return {"status": "ok"}


@app.post("/ocr/scan")
async def scan_ktp(file: UploadFile = File(...)):
    """
    Accept KTP image, run OCR, parse fields, return structured JSON.
    """
    # Validate file type (lenient: also allow application/octet-stream
    # since the Go backend proxy may not preserve the original MIME type)
    allowed_types = [
        "image/jpeg", "image/png", "image/jpg", "image/bmp", "image/tiff",
        "application/octet-stream",  # Go multipart fallback
    ]
    print(f"[OCR] Received file: {file.filename}, content_type: {file.content_type}")
    if file.content_type and file.content_type not in allowed_types:
        raise HTTPException(
            status_code=400,
            detail=f"Invalid file type: {file.content_type}. Allowed: {allowed_types}"
        )

    # Save uploaded file to temp location
    upload_dir = "/tmp/ocr_uploads"
    os.makedirs(upload_dir, exist_ok=True)

    ext = os.path.splitext(file.filename)[1] if file.filename else ".jpg"
    temp_filename = f"{uuid.uuid4()}{ext}"
    temp_path = os.path.join(upload_dir, temp_filename)

    try:
        with open(temp_path, "wb") as buffer:
            shutil.copyfileobj(file.file, buffer)

        # Run OCR
        raw_text = process_image(temp_path)

        # Parse KTP fields
        parsed = parse_ktp_text(raw_text)

        return {
            "raw_text": raw_text,
            "parsed": parsed
        }

    except Exception as e:
        raise HTTPException(status_code=500, detail=f"OCR processing failed: {str(e)}")

    finally:
        # Clean up temp file
        if os.path.exists(temp_path):
            os.remove(temp_path)


if __name__ == "__main__":
    import uvicorn
    port = int(os.getenv("PORT", "5000"))
    uvicorn.run("main:app", host="0.0.0.0", port=port, reload=True)
