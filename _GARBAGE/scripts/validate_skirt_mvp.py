import json
from pathlib import Path

root = Path(__file__).resolve().parents[1]
bundle_path = root / "learning/courses/skirt-silhouette-mvp/config/default.json"
registry_path = root / "learning/registry.json"
index_path = root / "learning/courses.index.json"

bundle = json.loads(bundle_path.read_text(encoding="utf-8"))
registry = json.loads(registry_path.read_text(encoding="utf-8"))
index = json.loads(index_path.read_text(encoding="utf-8"))

course = bundle["course"]
assert course["id"] == "skirt-silhouette-mvp"
assert index["courses"][course["id"]]["active"] is True

units = course["units"]
unit_ids = {u["id"] for u in units}
assert course["entry"] in unit_ids
assert any(u.get("next") is None for u in units), "missing terminal unit"
for unit in units:
    for key in ("next", "onCorrect", "onWrong"):
        target = unit.get(key)
        assert target is None or target in unit_ids, f"{unit['id']}: broken {key}={target}"
    assert unit["screen"] in bundle["screens"], f"missing screen {unit['screen']}"
    assert unit["content"] in bundle["contents"], f"missing content {unit['content']}"
    if unit["type"] == "exercise":
        ex_id = unit["exercise"]
        assert ex_id in bundle["exercises"], f"missing exercise {ex_id}"
        ex = bundle["exercises"][ex_id]
        data = bundle["contents"][unit["content"]]["data"]
        assert len(data.get("options", [])) >= 2
        option_ids = {o["id"] for o in data["options"]}
        assert ex["correctAnswer"] in option_ids

for key, screen in bundle["screens"].items():
    assert screen["id"] == key
    element_ids = {e["id"] for e in screen["elements"]}
    bound = {(b["element"], b["property"]) for b in screen["bindings"]}
    for element in screen["elements"]:
        assert element["type"] in registry["elements"], f"unknown element type {element['type']}"
        required = registry["elements"][element["type"]]["bindings"]
        for prop, definition in required.items():
            if definition.get("required"):
                assert (element["id"], prop) in bound, f"missing binding {key}.{element['id']}.{prop}"
    for binding in screen["bindings"]:
        assert binding["element"] in element_ids

for key, content in bundle["contents"].items():
    assert content["id"] == key
for key, exercise in bundle["exercises"].items():
    assert exercise["id"] == key

print(f"OK: {len(units)} units, {len(bundle['screens'])} screens, {len(bundle['contents'])} content items, {len(bundle['exercises'])} exercises")
print("OK: unit transitions, required screen bindings, exercise answer keys, and course index")
