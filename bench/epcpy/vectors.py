# Writes the differential vectors of the EPC parts into tests/sources/epcpy (launchpad docs/platform/gears.md section
# 2.4): epcpy 0.1.8 (https://github.com/nedap/retail-epcpy) reads each binary encoding of tests/cases/parse-epc.json
# with a TDS 2.3 header before TDS 2.0 (2C to 41) and turns each bracketed GS1 element string of
# tests/cases/encode-epc.json without a coding into an EPC (TDS 2.3 section 7); each vector is its Pure Identity URI,
# or "invalid" when it refuses the value. The root module's tests compare the cases with them. Run from bench/epcpy
# after changing those cases: uv run --no-project --with epcpy==0.1.8 python -I vectors.py
import json
import pathlib

from epcpy import hex_to_tag_encodable
from epcpy.epc_schemes import CPI, GDTI, GIAI, GINC, GRAI, GSIN, GSRN, GSRNP, ITIP, LGTIN, PGLN, SGCN, SGLN, SGTIN, SSCC, UPUI

# TDS 2.3 section 7: the scheme each GS1 key AI becomes; AI 01 is SGTIN with AI 21 and LGTIN with AI 10.
SCHEMES = [("235", UPUI), ("8006", ITIP), ("01", None), ("00", SSCC), ("414", SGLN), ("8003", GRAI), ("8004", GIAI),
           ("8018", GSRN), ("8017", GSRNP), ("253", GDTI), ("8010", CPI), ("255", SGCN), ("401", GINC), ("402", GSIN),
           ("417", PGLN)]

tests = pathlib.Path(__file__).resolve().parents[2] / "tests"


def cases(name):
    return json.loads((tests / "cases" / name).read_text())["cases"]


def binary(v):
    try:
        return hex_to_tag_encodable(v).epc_uri
    except Exception:
        return "invalid"


def element_string(v, cp):
    try:
        for ai, scheme in SCHEMES:
            if "(" + ai + ")" in v:
                if scheme is None:
                    scheme = SGTIN if "(21)" in v else LGTIN if "(10)" in v else None
                if scheme is None:
                    return "invalid"
                return scheme.from_gs1_element_string(v, cp).epc_uri
    except Exception:
        pass
    return "invalid"


def write(name, vectors):
    out = tests / "sources" / "epcpy" / name
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(vectors, indent=1, ensure_ascii=False) + "\n")


write("parse-epc.json", [{"value": c["value"], "epcpy": binary(c["value"])} for c in cases("parse-epc.json")
                         if c["value"] and not c["value"].startswith("urn:") and not "E6" <= c["value"][:2].upper() <= "FD"])
encode = []
for c in cases("encode-epc.json"):
    params = c.get("params") or {}
    if c["value"].startswith("(") and params.get("coding") is None:
        encode.append({"params": params, "value": c["value"],
                       "epcpy": element_string(c["value"], params.get("company_prefix_length"))})
write("encode-epc.json", encode)
