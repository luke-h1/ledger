# Sourced helper. resolve_sim [preferred-name] -> sets SIM_UDID, SIM_NAME.
# Picks, in order: a booted iPhone matching the preferred name, any iPhone
# matching the preferred name, a booted iPhone, else the iPhone on the newest
# iOS runtime. Keeps the scripts working on any machine's simulator set.
resolve_sim() {
  local out
  out=$(WANT="${1:-}" python3 <<'PY'
import json, os, re, subprocess, sys
want = os.environ.get("WANT", "").strip().lower()
data = json.loads(subprocess.check_output(
    ["xcrun", "simctl", "list", "devices", "available", "--json"]))
cands = []
for runtime, devs in data.get("devices", {}).items():
    m = re.search(r"iOS[- ](\d+)[.-](\d+)", runtime)
    ver = (int(m.group(1)), int(m.group(2))) if m else (0, 0)
    for d in devs:
        if not d.get("isAvailable"):
            continue
        if not d.get("name", "").lower().startswith("iphone"):
            continue
        cands.append({
            "udid": d["udid"],
            "name": d["name"],
            "booted": d.get("state") == "Booted",
            "match": bool(want) and want in d["name"].lower(),
            "ver": ver,
        })
if not cands:
    sys.exit(1)
cands.sort(key=lambda c: (c["match"], c["booted"], c["ver"]), reverse=True)
c = cands[0]
print(f'{c["udid"]}\t{c["name"]}')
PY
) || return 1
  SIM_UDID=${out%%$'\t'*}
  SIM_NAME=${out#*$'\t'}
}
