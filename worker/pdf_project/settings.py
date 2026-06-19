"""PDF worker Django project settings."""
from pathlib import Path
import os

BASE_DIR = Path(__file__).resolve().parent.parent
SECRET_KEY = os.environ.get("DJANGO_SECRET_KEY", "dev-worker-only")
DEBUG = False
INSTALLED_APPS = ["pdfapp.apps.PdfappConfig"]
USE_TZ = True
TIME_ZONE = "UTC"
