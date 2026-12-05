# Differential reference for the part "EPC 与 GS1 数据": epcpy 0.1.8 (https://github.com/nedap/retail-epcpy) turns the
# bracketed GS1 element strings of tests/cases/encode-epc.json into EPCs (TDS 2.3 section 7) and its Pure Identity
# URIs are compared with the cases. Run from bench/epcpy with epcpy==0.1.8 installed: python -I gs1.py
import json
import pathlib

from epcpy.epc_schemes import CPI, GDTI, GIAI, GINC, GRAI, GSIN, GSRN, GSRNP, ITIP, LGTIN, PGLN, SGCN, SGLN, SGTIN, SSCC, UPUI

# TDS 2.3 section 7: the scheme each GS1 key AI becomes; AI 01 is SGTIN with AI 21 and LGTIN with AI 10.
SCHEMES = [("235", UPUI), ("8006", ITIP), ("01", None), ("00", SSCC), ("414", SGLN), ("8003", GRAI), ("8004", GIAI),
           ("8018", GSRN), ("8017", GSRNP), ("253", GDTI), ("8010", CPI), ("255", SGCN), ("401", GINC), ("402", GSIN),
           ("417", PGLN)]

cases = json.loads((pathlib.Path(__file__).parents[2] / "tests" / "cases" / "encode-epc.json").read_text())["cases"]
same = total = 0
for c in cases:
    v, params = c["value"], c.get("params") or {}
    if not v.startswith("(") or params.get("coding") is not None:
        continue
    want = c.get("pure_identity") if c["valid"] else "invalid"
    got = "invalid"
    try:
        for ai, scheme in SCHEMES:
            if "(" + ai + ")" in v:
                if scheme is None:
                    scheme = SGTIN if "(21)" in v else LGTIN if "(10)" in v else None
                if scheme is not None:
                    got = scheme.from_gs1_element_string(v, params.get("company_prefix_length")).epc_uri
                break
    except Exception:
        got = "invalid"
    total += 1
    same += got == want
    if got != want:
        print("differs", repr(v), repr(got), "want", repr(want))
print("same %d/%d" % (same, total))
