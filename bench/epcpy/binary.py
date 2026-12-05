# Differential reference for the part "EPC 二进制": epcpy 0.1.8 (https://github.com/nedap/retail-epcpy) reads the
# binary encodings of tests/cases/parse-epc.json (TDS 2.3 headers 2C to 41) and its Pure Identity URIs are compared
# with the cases. Run from bench/epcpy with epcpy==0.1.8 installed: python -I binary.py
import json
import pathlib

from epcpy import hex_to_tag_encodable

cases = json.loads((pathlib.Path(__file__).parents[2] / "tests" / "cases" / "parse-epc.json").read_text())["cases"]
same = total = 0
for c in cases:
    v = c["value"]
    if not v or v.startswith("urn:") or "E6" <= v[:2].upper() <= "FD":
        continue
    want = c.get("pure_identity") if c["valid"] else "invalid"
    try:
        got = hex_to_tag_encodable(v).epc_uri
    except Exception:
        got = "invalid"
    total += 1
    same += got == want
    if got != want:
        print("differs", v, repr(got), "want", repr(want))
print("same %d/%d" % (same, total))
