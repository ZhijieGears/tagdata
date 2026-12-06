# Writes the differential vectors of the part UDI into tests/sources/accessgudid (launchpad docs/platform/gears.md
# section 2.4): the answer of the AccessGUDID Parse UDI API v3
# (https://accessgudid.nlm.nih.gov/resources/developers/v3/parse_udi_api) to each case of tests/cases/parse-udi.json
# of the agencies it reads (GS1, HIBCC and ICCBBA), the fields it gives as it gives them, or its error. The root
# module's tests compare the cases with them. Run from bench/accessgudid after changing those cases (one request per
# case): python3 -I vectors.py
import json
import pathlib
import time
import urllib.error
import urllib.parse
import urllib.request

tests = pathlib.Path(__file__).resolve().parents[2] / "tests"
API = "https://accessgudid.nlm.nih.gov/api/v3/parse_udi.json?udi="
FIELDS = ["issuingAgency", "di", "lotNumber", "serialNumber", "expirationDate", "manufacturingDate", "donationId"]

out = []
for c in json.loads((tests / "cases" / "parse-udi.json").read_text())["cases"]:
    if c.get("agency") not in ("gs1", "hibcc", "iccbba"):
        continue
    req = urllib.request.Request(API + urllib.parse.quote(c["value"], safe=""), headers={"User-Agent": "Claude-Code"})
    try:
        with urllib.request.urlopen(req, timeout=30) as r:
            body = json.loads(r.read())
        answer = {k: body[k] for k in FIELDS if body.get(k)}
    except urllib.error.HTTPError as e:
        answer = {"error": e.code}
    out.append({"value": c["value"], "accessgudid": answer})
    time.sleep(0.5)
path = tests / "sources" / "accessgudid" / "parse-udi.json"
path.parent.mkdir(parents=True, exist_ok=True)
path.write_text(json.dumps(out, indent=1, ensure_ascii=False) + "\n")
