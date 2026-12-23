"""Check, render and package one edition: python3 export.py <edition dir>

The edition dir holds the three SVGs and edition.json:
{"version": "v1.2.3", "tag": "v1.2.3 · tracking pi 1.2.0",
 "posters": [{"name": "01-slug", "headline": "Exact headline from the brief",
              "required": ["words that must be visible"],
              "exact_labels": ["text elements that must match letter for letter"]}, ...]}
"""
import base64
import hashlib
import json
import os
import struct
import subprocess
import sys
import xml.etree.ElementTree as ET
import zipfile
from pathlib import Path

KIT = Path(__file__).resolve().parent
NS = '{http://www.w3.org/2000/svg}'
CREDIT = 'Go Gopher: Renée French · CC BY 4.0'
root = Path(sys.argv[1]).resolve()
edition = json.loads((root / 'edition.json').read_text())
posters = edition['posters']
assert len(posters) == 3, 'an edition is three posters'
env = {**os.environ, 'PANGOCAIRO_BACKEND': 'fc'}  # macOS: use the bundled fonts, as Linux does


def render(source, width, height, target):
    subprocess.run(['rsvg-convert', '-w', str(width), '-h', str(height), str(source), '-o', str(target)], check=True, timeout=60, env=env)


master = ET.parse(KIT / 'reference/character-master.svg').getroot()
expected = [ET.tostring(e) for e in next(e for e in master.iter() if e.get('id') == 'recorded-gopher-core')]
manifest = []
for number, p in enumerate(posters, 1):
    name = p['name']
    doc = ET.parse(root / f'{name}.svg').getroot()
    assert doc.get('viewBox') == '0 0 900 1200', name
    for e in doc.iter():
        assert e.tag.rsplit('}', 1)[-1] not in {'script', 'foreignObject', 'image', 'iframe'}, (name, e.tag)
        for key, value in e.attrib.items():
            assert not key.lower().startswith('on'), (name, key)
            assert key.rsplit('}', 1)[-1] != 'href' or value.startswith('#'), (name, value)
    labels = [''.join(e.itertext()) for e in doc.iter(NS + 'text')]
    visible = ' '.join(' '.join(labels).split())
    for want in [edition['tag'], CREDIT, f'{number}/3', p['headline'], *p.get('required', [])]:
        assert ' '.join(want.split()).casefold() in visible.casefold(), f'{name}: not visible: {want!r}'
    for want in p.get('exact_labels', []):
        assert want in labels, f'{name}: no text element is exactly {want!r}'
    cores = [e for e in doc.iter() if (e.get('id') or '').startswith('gopher-core')]
    assert cores, f'{name}: no gopher core'
    for core in cores:
        inner = list(core)[0]
        a, b, c, d = [float(v) for v in inner.get('transform')[7:-1].split()[:4]]
        assert b == c == 0 and abs(abs(a) - d) < 1e-9, f'{name}: gopher is not uniformly scaled'
        assert [ET.tostring(e) for e in inner] == expected, f'{name}: gopher core differs from the master'
    for w, h, suffix in [(1800, 2400, ''), (900, 1200, '-review'), (390, 520, '-phone')]:
        render(root / f'{name}.svg', w, h, root / f'{name}{suffix}.png')
    data = (root / f'{name}.png').read_bytes()
    assert struct.unpack('>II', data[16:24]) == (1800, 2400) and len(data) < 5_000_000, name
    manifest.append({'file': f'{name}.png', 'bytes': len(data), 'sha256': hashlib.sha256(data).hexdigest()})

sheet = ET.Element('svg', xmlns=NS[1:-1], width='1620', height='720', viewBox='0 0 2700 1200')
for i, p in enumerate(posters):
    uri = 'data:image/png;base64,' + base64.b64encode((root / f"{p['name']}-review.png").read_bytes()).decode()
    ET.SubElement(sheet, 'image', x=str(i * 900), y='0', width='900', height='1200', href=uri)
tmp = root / '.sheet.svg'
ET.ElementTree(sheet).write(tmp, encoding='utf-8', xml_declaration=True)
render(tmp, 1620, 720, root / 'contact-sheet.png')
tmp.unlink()
(root / 'export-manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')

package = root / f"pi-go-{edition['version']}-posters.zip"
with zipfile.ZipFile(package, 'w', zipfile.ZIP_DEFLATED) as z:
    for p in posters:
        z.write(root / f"{p['name']}.png", f"{p['name']}.png")
        z.write(root / f"{p['name']}.svg", f"SVG/{p['name']}.svg")
    for extra in ['README.md', 'alt-text.md', 'brief.md']:
        if (root / extra).exists():
            z.write(root / extra, extra)
with zipfile.ZipFile(package) as z:
    assert z.testzip() is None
print(f'OK: checks passed, rendered and packaged {package.name}')
