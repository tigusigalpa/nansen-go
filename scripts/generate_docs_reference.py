#!/usr/bin/env python3
"""Regenerate the Docs7 endpoint reference from SDK service method signatures."""
import argparse
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "docs7" / "reference.mdx"
METHOD = re.compile(
    r"(?m)^func \(\w+ \*(\w+)Service\) (\w+)\(ctx context\.Context"
    r"(?:, req \*(\w+))?\) \(\*(\w+), error\) \{"
)
ROUTE = re.compile(
    r'doRequest\(ctx, (?:"(GET|POST)"|http\.Method(Get|Post)), "([^"]+)"'
)
ORDER = ("Account", "SmartMoney", "Funds", "TokenGodMode", "Profiler",
         "Portfolio", "Perps", "Historical", "ProjectFinancials")
URL = "https://pkg.go.dev/github.com/tigusigalpa/nansen-go"

def render():
    groups = {name: [] for name in ORDER}
    routes = set()
    for path in sorted(ROOT.glob("*.go")):
        if path.name.endswith("_test.go"):
            continue
        text = path.read_text(encoding="utf-8")
        for method in METHOD.finditer(text):
            service, name, request, response = method.groups()
            end = text.find("\nfunc ", method.end())
            body = text[method.end():end if end != -1 else len(text)]
            route = ROUTE.search(body)
            if route is None:
                raise RuntimeError(f"No HTTP route found for {service}.{name}")
            verb = route.group(1) or route.group(2).upper()
            endpoint = route.group(3)
            routes.add((verb, endpoint))
            groups[service].append((name, request, response, verb, endpoint))

    lines = [
        "---", 'title: "SDK method reference"',
        'description: "Read-only Go service methods, typed requests, responses and REST paths"',
        "---", "",
        f"This reference lists {sum(map(len, groups.values()))} public service methods covering {len(routes)} unique routes.",
        "Exact-filter variants share existing REST paths. The SDK does not implement trading execution.",
        "Each method receives a context.Context first. Click a method or type for Go package documentation.",
        "A beta endpoint is retained only where the provider still documents the beta route.", "",
    ]
    for service, methods in groups.items():
        lines.extend([f"## {service}", "",
                      "| Method | Request type | Response type | REST route |",
                      "| --- | --- | --- | --- |"])
        for name, request, response, verb, endpoint in sorted(methods):
            req = f"[`{request}`]({URL}#{request})" if request else "No request body"
            lines.append(f"| [`{name}`]({URL}#{service}Service.{name}) | {req} | [`{response}`]({URL}#{response}) | `{verb} {endpoint}` |")
        lines.append("")
    lines.append("Generated from Go source with `python3 scripts/generate_docs_reference.py`. Run with `--check` to verify the checked-in table.")
    return "\n".join(lines) + "\n"

if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    rendered = render()
    if args.check:
        if OUT.read_text(encoding="utf-8") != rendered:
            raise SystemExit("SDK reference is out of sync")
        print("SDK reference is current")
    else:
        OUT.write_text(rendered, encoding="utf-8", newline="\n")
        print("Generated", OUT.name)
