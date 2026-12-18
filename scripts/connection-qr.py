#!/usr/bin/env python3
"""A QR code that sets up one connection in Corp Libre VPN ("Set up with a QR code").

usage: connection-qr.py <connection file> <out.png>     (needs: pip install "qrcode[pil]")

The code holds the whole file, private key included: treat the image like the file itself,
show it only to the person it is for, and delete it afterwards.
"""
import base64, gzip, json, sys

import qrcode

source, out = sys.argv[1:]
text = open(source, encoding="utf-8").read()
if text.lstrip().startswith("{"):
    # An N3IWF connection file does not fit into one code as it is.
    compact = json.dumps(json.loads(text), separators=(",", ":"), ensure_ascii=False).encode()
    text = "LVPN1:" + base64.b64encode(gzip.compress(compact, 9)).decode()
code = qrcode.QRCode(error_correction=qrcode.constants.ERROR_CORRECT_L, box_size=6, border=4)
code.add_data(text)
code.make(fit=True)
code.make_image().save(out)
print(f"{out}: {len(text)} characters, QR version {code.version}")
