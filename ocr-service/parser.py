import json


def parse_ktp_text(raw_text: str) -> dict:
    """
    Parse the structured JSON string returned by the Gemini AI Smart Extractor.
    Bypasses all fragile Regex logic as the AI handles spatial layout and OCR glitches.
    """
    try:
        # The text coming from ocr_engine is now a JSON string produced by Gemini
        data = json.loads(raw_text.strip())
        return data
    except json.JSONDecodeError:
        print("[ERROR] Failed to parse expected JSON from AI. Returning empty dictionary.")
        return {}
