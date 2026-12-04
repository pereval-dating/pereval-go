"""Compare requests made by Go fixtures with the partner API's OpenAPI paths (requires PyYAML)."""
import json
import re
import subprocess
import sys
from pathlib import Path

import yaml

docs = Path(sys.argv[1])
paths = yaml.safe_load((docs / "openapi.yaml").read_text())["paths"]
commerce = json.loads((docs / "commerce-pilot.openapi.json").read_text())["paths"]
expected = set()
for path, methods in paths.items():
    if "$ref" in methods:
        methods = commerce[path]
    for method in methods:
        if method in {"get", "put", "post", "delete", "patch", "head", "options", "trace"}:
            expected.add(method.upper() + " " + path)

log = subprocess.check_output(["go", "test", "-count=1", "-v", "."], text=True)
actual = set(re.findall(r"route ([A-Z]+ /\S+)", log))
missing = []
for operation in sorted(expected):
    pattern = re.sub(r"\{[^}]+\}", "[^/]+", operation)
    if not any(re.fullmatch(pattern, route) for route in actual):
        missing.append(operation)
if missing or not expected:
    sys.exit("Missing SDK test routes: " + ", ".join(missing))
print(f"{len(expected)} OpenAPI operations exercised")
