"""Render the approved editions to look at: python3 references.py <empty dir>

The repo keeps no pictures, only the code that draws them.
"""
import shutil
import subprocess
import sys
from pathlib import Path

KIT = Path(__file__).resolve().parent
out = Path(sys.argv[1]).resolve()
for example in sorted((KIT / 'examples').iterdir()):
    folder = out / example.name
    folder.mkdir(parents=True, exist_ok=True)
    shutil.copy2(example / 'edition.json', folder)
    subprocess.run([sys.executable, str(example / 'draw.py'), str(folder)], check=True)
    subprocess.run([sys.executable, str(KIT / 'export.py'), str(folder)], check=True)
    print(folder / 'contact-sheet.png')
