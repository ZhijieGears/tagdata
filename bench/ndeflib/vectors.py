# Writes the differential vectors of the NDEF parts into tests/sources/ndeflib (launchpad docs/platform/gears.md
# section 2.4): ndeflib 0.3.3 (https://github.com/nfcpy/ndeflib/tree/v0.3.3) reads each message of
# tests/cases/parse-ndef.json without a container, strictly (errors="strict"), and writes each valid message of
# tests/cases/encode-ndef.json. A read message is "invalid" or its records in the contract's form (tnf, type, id,
# payload, and the text or URI of Text and URI records); a written one is its upper-case hex. The root module's tests
# compare the cases with them. Run from bench/ndeflib after changing those cases:
# uv run --no-project --with ndeflib==0.3.3 python -I vectors.py
import json
import pathlib

import ndef

tests = pathlib.Path(__file__).resolve().parents[2] / "tests"

# ndeflib 0.3.3 writes a record's TNF and type as one string (ndef/record.py Record.type).
PREFIX = {"well_known": "urn:nfc:wkt:", "external": "urn:nfc:ext:"}


def cases(name):
    return json.loads((tests / "cases" / name).read_text())["cases"]


def tnf_type(t):
    if t == "":
        return "empty", ""
    if t == "unknown":
        return "unknown", ""
    if t == "unchanged":
        return "unchanged", ""
    for tnf, p in PREFIX.items():
        if t.startswith(p):
            return tnf, t[len(p):]
    if "/" in t and ":" not in t.split("/")[0]:
        return "media", t
    return "absolute_uri", t


def read(v):
    try:
        recs = list(ndef.message_decoder(bytes.fromhex(v), errors="strict"))
    except Exception:
        return "invalid"
    out = []
    for r in recs:
        tnf, typ = tnf_type(r.type)
        o = {"tnf": tnf, "type": typ, "id": r.name, "payload": bytes(r.data).hex().upper()}
        if isinstance(r, ndef.TextRecord):
            o["text"] = {"text": r.text, "language": r.language, "encoding": r.encoding.lower()}
        if isinstance(r, ndef.UriRecord):
            o["uri"] = r.iri
        out.append(o)
    return out


def text(t):
    return ndef.TextRecord(t["text"], t.get("language", "en"), t.get("encoding", "utf-8").upper())


def record(i):
    if "uri" in i:
        r = ndef.UriRecord(i["uri"])
    elif "text" in i:
        r = text(i["text"])
    elif "smart_poster" in i:
        sp = i["smart_poster"]
        r = ndef.SmartposterRecord(sp["uri"])
        for t in sp.get("titles", []):
            r.set_title(t["text"], t.get("language", "en"), t.get("encoding", "utf-8").upper())
        if "action" in sp:
            r.action = {"do": "exec"}.get(sp["action"], sp["action"])
        if "size" in sp:
            r.resource_size = sp["size"]
        if "type" in sp:
            r.resource_type = sp["type"]
        for ic in sp.get("icons", []):
            r.add_icon(ic["type"], bytes.fromhex(ic["data"]))
    else:
        tnf, typ = i["tnf"], i.get("type", "")
        t = {"empty": "", "unknown": "unknown"}.get(tnf, PREFIX.get(tnf, "") + typ)
        r = ndef.Record(t, "", bytes.fromhex(i.get("payload", "")))
    r.name = i.get("id", "")
    return r


def write(value):
    try:
        return b"".join(ndef.message_encoder([record(i) for i in value["records"]])).hex().upper()
    except Exception as e:
        return "error: " + type(e).__name__


def save(name, vectors):
    out = tests / "sources" / "ndeflib" / name
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(vectors, indent=1, ensure_ascii=False) + "\n")


save("parse-ndef.json", [{"value": c["value"], "ndeflib": read(c["value"])} for c in cases("parse-ndef.json")
                         if not c.get("params")])
save("encode-ndef.json", [{"value": c["value"], "ndeflib": write(c["value"])} for c in cases("encode-ndef.json")
                          if c["valid"]])
