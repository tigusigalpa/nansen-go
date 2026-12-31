#!/usr/bin/env python3
"""Generate additive, read-only analytics models and methods from Nansen OpenAPI.

Usage: python3 scripts/generate_analytics.py /path/to/openapi.json
Then run gofmt and go test ./... with Go 1.22 or later. No runtime dependency.
Only this explicitly reviewed analytics allowlist is generated. The existing
SDK models are not replaced and trading/feedback/payment endpoints are excluded.
"""
import json
import re
import sys
from pathlib import Path

root = Path(__file__).resolve().parents[1]
spec = json.loads(Path(sys.argv[1]).read_text())
defs = spec["components"]["schemas"]
paths = spec["paths"]

# Explicit mapping retains stable SDK service names. Beta paths without a
# published sunset use their real beta route, not a guessed v1 equivalent.
operations = [
    ("Account", "Get", "/api/v1/account"),
    ("Funds", "Holdings", "/api/v1beta1/funds/holdings"),
    ("SmartMoney", "PerpTrades", "/api/v1/smart-money/perp-trades"),
    ("SmartMoney", "PnLLeaderboard", "/api/v1/smart-money/pnl-leaderboard"),
    ("Profiler", "PerpPositions", "/api/v1/profiler/perp-positions"),
    ("Profiler", "PerpTrades", "/api/v1/profiler/perp-trades"),
    ("Profiler", "PerpPnLSummary", "/api/v1/profiler/perp-pnl-summary"),
    ("TokenGodMode", "PerpPositions", "/api/v1/tgm/perp-positions"),
    ("TokenGodMode", "PerpTrades", "/api/v1/tgm/perp-trades"),
    ("TokenGodMode", "PerpPnLLeaderboard", "/api/v1/tgm/perp-pnl-leaderboard"),
    ("Perps", "Screener", "/api/v1/perp-screener"),
    ("Perps", "Leaderboard", "/api/v1/perp-leaderboard"),
    ("TokenGodMode", "TokenOHLCV", "/api/v1/tgm/token-ohlcv"),
    ("TokenGodMode", "Transfers", "/api/v1/tgm/transfers"),
    ("TokenGodMode", "Holders", "/api/v1/tgm/holders"),
    ("Profiler", "AddressTransactions", "/api/v1/profiler/address/transactions"),
    ("Profiler", "TransactionLookup", "/api/v1/transaction-with-token-transfer-lookup"),
    ("TokenGodMode", "Flows", "/api/v1/tgm/flows"),
    ("Historical", "HistoricalTransactionLookup", "/api/v1/profiler/historical-transaction-lookup"),
    ("Historical", "HistoricalTokenDEXTrades", "/api/v1/tgm/historical-dex-trades"),
    ("Historical", "HistoricalTokenWhoBoughtSold", "/api/v1/tgm/historical-who-bought-sold"),
    ("Historical", "HistoricalTokenPnLLeaderboard", "/api/v1/tgm/historical-pnl-leaderboard"),
    ("Historical", "HistoricalTokenOHLCV", "/api/v1beta1/tgm/historical-token-ohlcv"),
    ("Historical", "HistoricalTokenPerpsFlows", "/api/v1beta1/tgm/historical-token-recent-flows-summary-perps"),
    ("Historical", "HistoricalTokenTopHolders", "/api/v1/tgm/historical-top-holders"),
    ("ProjectFinancials", "Timeseries", "/api/v1beta1/project-financials/timeseries"),
    ("ProjectFinancials", "Projects", "/api/v1beta1/project-financials/projects"),
    ("ProjectFinancials", "Ranking", "/api/v1beta1/project-financials/ranking"),
    ("ProjectFinancials", "Summary", "/api/v1beta1/project-financials/summary"),
    ("Historical", "HistoricalTokenQuantScores", "/api/v1/tgm/historical-token-quant-scores"),
    ("Historical", "HistoricalTokenScreener", "/api/v1beta1/token-screener/historical"),
    ("Historical", "HistoricalAddressTokenBalances", "/api/v1/profiler/address/historical-token-balances"),
    ("Historical", "HistoricalAddressTransactions", "/api/v1/profiler/address/historical-transactions"),
]
new_services = ["Account", "Funds", "Perps", "ProjectFinancials"]
reuse = {
    "PaginationInfo": "PaginationInfo",
    "PaginationRequest": "PaginationRequest",
    "DateRange": "DateRange",
    "NumericRangeFilter": "ExactNumericRangeFilter",
    "IntegerRangeFilter": "IntegerRangeFilter",
    "SortDirection": "SortDirection",
    "LabelType": "SmartMoneyLabel",
    "TraderType": "TraderType",
    "HistoricalSmartMoneyFilterType": "HistoricalSmartMoneyFilterType",
}
# Existing declarations must retain their original public names and shapes.
existing = set()
for p in root.glob("*.go"):
    if p.name.startswith("analytics_") or p.name.endswith("_test.go"):
        continue
    existing.update(re.findall(r"^type (\w+) ", p.read_text(), re.M))

def ref_name(x):
    return x["$ref"].rsplit("/", 1)[1]

def unpack(x):
    if "$ref" in x:
        return defs[ref_name(x)]
    return x

def alternatives(x):
    return [v for v in x.get("anyOf", x.get("oneOf", [])) if v.get("type") != "null"]

def enum_values(x):
    x = unpack(x)
    if "enum" in x:
        return x["enum"]
    if "items" in x:
        return enum_values(x["items"])
    for v in alternatives(x):
        if vals := enum_values(v):
            return vals
    return []

def ident(s):
    special = {"id":"ID","usd":"USD","usdc":"USDC","usdt":"USDT","pnl":"PnL",
               "roi":"ROI","api":"API","dex":"DEX","cex":"CEX","fdv":"FDV",
               "ohlcv":"OHLCV","tvl":"TVL","url":"URL","tx":"Tx","utc":"UTC",
               "btc":"BTC","eth":"ETH","evm":"EVM","apy":"APY","apr":"APR"}
    chunks = re.findall(r"[A-Za-z0-9]+", s)
    return "".join(special.get(c.lower(), c[:1].upper() + c[1:]) for c in chunks) or "Value"

def go_name(n):
    if n in reuse:
        return reuse[n]
    # Chain strings keep the SDK's existing Chain type. Requests are checked
    # against their endpoint's actual chain enum, not a universal allowlist.
    if n.endswith("Chain") and defs[n].get("type") == "string" and "enum" in defs[n]:
        return "Chain"
    return "Analytics" + n if n in existing else n

usage = {}
def collect(x, mode):
    if "$ref" in x:
        n = ref_name(x)
        if go_name(n) in reuse.values() or go_name(n) == "Chain":
            return
        if mode in usage.get(n, set()):
            return
        usage.setdefault(n,set()).add(mode)
        collect(defs[n], mode)
        return
    if isinstance(x, dict):
        for v in x.get("properties", {}).values():
            collect(v, mode)
        for v in alternatives(x):
            collect(v, mode)
        if isinstance(x.get("items"),dict):
            collect(x["items"],mode)
        if isinstance(x.get("additionalProperties"),dict):
            collect(x["additionalProperties"],mode)

def wire_type(x, optional, mode):
    if "$ref" in x:
        n = ref_name(x)
        ret = go_name(n)
        if optional and not ret.startswith("[]"):
            return "*" + ret
        return ret
    alts = alternatives(x)
    if alts:
        nullable = any(v.get("type") == "null" for v in x.get("anyOf", x.get("oneOf", [])))
        if len(alts) == 1:
            return wire_type(alts[0],optional or nullable,mode)
        # Keep genuine heterogeneous unions lossless on the wire. For requests,
        # string-or-list values can be provided with ordinary Go values.
        if mode == "request":
            return "any"
        return "json.RawMessage"
    t = x.get("type")
    if t == "array":
        return "[]" + wire_type(x.get("items",{}),False,mode)
    if t == "object":
        additional = x.get("additionalProperties")
        if isinstance(additional,dict):
            return "map[string]" + wire_type(additional,False,mode)
        return "map[string]json.RawMessage"
    if t == "number":
        # Exact response numbers distinguish missing/null/zero; request values
        # are pointers when optional so omitempty works with Go 1.22.
        return "*ExactNumber" if mode == "request" and optional else "ExactNumber"
    ret = {"string":"string","integer":"int64","boolean":"bool"}.get(t)
    if ret:
        return "*" + ret if optional else ret
    if t is None:
        return "any" if mode == "request" else "json.RawMessage"
    raise ValueError(f"Unmapped schema: {x}")

def sample(x, request=True):
    """Minimal schema-shaped synthetic fixture; never sent to real Nansen."""
    if "$ref" in x and ref_name(x)=="DateRange":
        return {"from":"2026-12-01T00:00:00Z","to":"2026-12-02T00:00:00Z"}
    x = unpack(x)
    if "enum" in x:
        values=x["enum"]
        return "ethereum" if "ethereum" in values else values[0]
    alts = alternatives(x)
    if alts:
        return sample(alts[0],request)
    t = x.get("type")
    if t == "object" or "properties" in x:
        return {k:sample(x["properties"][k],request) for k in x.get("required",[])}
    if t == "array":
        return [sample(x.get("items",{}),request)]
    if t == "string":
        if x.get("format") == "date":return "2026-12-01"
        if x.get("format") == "date-time":return "2026-12-01T00:00:00Z"
        return "sample"
    if t == "integer":return 1
    if t == "number":return 1.125
    if t == "boolean":return False
    return {}

rows=[]
matrix={}
for service, method, path in operations:
    verb = "get" if service=="Account" else "post"
    op=paths[path][verb]
    req=op.get("requestBody",{}).get("content",{}).get("application/json",{}).get("schema")
    response=op["responses"]["200"]["content"]["application/json"]["schema"]
    if req:
        collect(req,"request")
        for k,v in unpack(req).get("properties",{}).items():
            if k in ("chain","chains") and (vals:=enum_values(v)):
                matrix[path]=vals
    collect(response,"response")
    if alternatives(response):
        if method!="TokenOHLCV":
            raise ValueError(f"Unexpected top-level response union: {path}")
        response_type="TokenOHLCVResult"
    else:
        response_type=go_name(ref_name(response))
    rows.append((service,method,path,verb,req,response,response_type))

header="// Code generated by scripts/generate_analytics.py from Nansen OpenAPI; DO NOT EDIT.\n\npackage nansen\n"
models=[header]
for n in sorted(usage):
    obj=defs[n]
    name=go_name(n)
    if "enum" in obj:
        base_type={"string":"string","integer":"int64"}.get(obj["type"])
        if not base_type:raise ValueError(n)
        models.append(f"// {name} holds a documented API enum value.\ntype {name} {base_type}\n\nconst (\n")
        used=set()
        for v in obj["enum"]:
            key=name+ident(str(v))
            if key in used:
                raise ValueError(f"Enum name collision {key}")
            used.add(key)
            models.append(f"\t{key} {name} = {json.dumps(v)}\n")
        models.append(")\n\n")
        continue
    mode="request" if "request" in usage[n] else "response"
    props=obj["properties"]
    models.append(f"// {name} represents the {n} API schema.\ntype {name} struct {{\n")
    used=set()
    for k,v in props.items():
        field=ident(k)
        if field in used:raise ValueError(f"Field collision {n}.{field}")
        used.add(field)
        optional=k not in obj.get("required",[])
        tp=wire_type(v,optional,mode)
        # New response ExactNumber fields have absent/null/zero state; unlike
        # requests, response structs are primarily for decoding.
        tag=k+(",omitempty" if optional else "")
        if v.get("deprecated"):
            models.append("\t// Deprecated: use the replacement described in the Nansen migration guide.\n")
        models.append(f"\t{field} {tp} `json:\"{tag}\"`\n")
    models.append("}\n\n")
body="".join(models)
if "json.RawMessage" in body:
    body=body.replace("package nansen\n","package nansen\n\nimport \"encoding/json\"\n",1)
(root/"analytics_models.go").write_text(body)

services=[header,'\nimport ( "context"; "fmt"; "net/http" )\n']
for s in new_services:
    services.append(f"\n// {s}Service provides read-only Nansen {s} endpoints.\ntype {s}Service struct {{ client *Client }}\n")
for service,method,path,verb,req,response,ret in rows:
    req_tp=go_name(ref_name(req)) if req else None
    params=", req *"+req_tp if req else ""
    services.append(f"\n// {method} queries {path}.\nfunc (s *{service}Service) {method}(ctx context.Context{params}) (*{ret}, error) {{\n")
    if req:
        services.append('\tif req == nil { return nil, fmt.Errorf("%w: request is required", ErrValidation) }\n')
        if service=="Perps" and method=="Screener":
            services.append('\tif req.Filters != nil && req.Filters.OnlySmartMoney != nil { cp := *req; f := *req.Filters; if f.TraderType == nil && *f.OnlySmartMoney { tt := PerpTraderTypeSm; f.TraderType = &tt }; f.OnlySmartMoney = nil; cp.Filters = &f; req = &cp }\n')
        if method=="HistoricalTokenScreener":
            services.append('\tif req.OnlySmartMoney != nil { cp := *req; if cp.TraderType == nil && *cp.OnlySmartMoney { tt := TraderSmartMoney; cp.TraderType = &tt }; cp.OnlySmartMoney = nil; req = &cp }\n')
        if method=="TokenOHLCV":
            services.append('\tif req.Date != nil && req.DateRange != nil { return nil, fmt.Errorf("%w: provide either date or date_range, not both", ErrValidation) }\n')
            services.append('\tif req.TokenAddress != nil && len(req.TokenAddresses)>0 { return nil, fmt.Errorf("%w: provide either token_address or token_addresses, not both", ErrValidation) }\n')
    services.append(f'\tresp := &{ret}{{}}\n\tif err := s.client.doRequest(ctx, http.Method{verb.capitalize()}, "{path}", {"req" if req else "nil"}, resp); err != nil {{ return nil, err }}\n\treturn resp, nil\n}}\n')
(root/"analytics_services.go").write_text("".join(services))

chain_file=[header,"\nvar analyticsEndpointChains = map[string][]string{\n"]
for path,values in sorted(matrix.items()):
    chain_file.append(f'\t"{path}": {{'+', '.join(map(json.dumps,values))+'},\n')
chain_file.append("}\n")
(root/"analytics_chains.go").write_text("".join(chain_file))

# The route test calls each public method against an in-memory server, tests
# the exact verb/path and verifies that the SDK can decode a schema-shaped row.
tests=[header,'''
import (
 "context"
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "reflect"
 "sync/atomic"
 "testing"
)
func TestAnalyticsRoutes(t *testing.T) {
''']
for service,method,path,verb,req,response,ret in rows:
    req_fixture=json.dumps(sample(req),separators=(",",":")) if req else ""
    if req and method=="TokenOHLCV":
        fixture=json.loads(req_fixture);fixture["token_address"]="sample";req_fixture=json.dumps(fixture,separators=(",",":"))
    resp_fixture=json.dumps(sample(response,False),separators=(",",":"))
    body_check = ""
    if req:
        body_check = (f'var actual, want map[string]any; '
                      f'if err:=json.NewDecoder(r.Body).Decode(&actual);err!=nil{{t.Error(err)}}; '
                      f'if err:=json.Unmarshal([]byte(`{req_fixture}`), &want);err!=nil{{t.Error(err)}}; '
                      f'if !reflect.DeepEqual(actual,want) {{ t.Errorf("wrong body: got %v want %v",actual,want) }}')
    tests.append(f''' t.Run("{service}.{method}", func(t *testing.T) {{
  var calls atomic.Int32
  srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {{
   calls.Add(1)
   if r.Method != "{verb.upper()}" || r.URL.Path != "{path}" {{ t.Errorf("wrong request: %s %s",r.Method,r.URL.Path) }}
   {body_check}
   w.Header().Set("Content-Type","application/json")
   if _, err := w.Write([]byte(`{resp_fixture}`)); err != nil {{ t.Error(err) }}
  }}))
  defer srv.Close()
  c := newTestClient(t,srv)
''')
    if req:
        tests.append(f'  var req {go_name(ref_name(req))}\n  if err:=json.Unmarshal([]byte(`{req_fixture}`), &req); err!=nil {{ t.Fatal(err) }}\n')
    tests.append(f'  got,err := c.{service}.{method}(context.Background(){", &req" if req else ""})\n  if err != nil || got == nil || calls.Load() != 1 {{ t.Fatalf("got=%v err=%v calls=%d",got,err,calls.Load()) }}\n }})\n')
tests.append("}\n")
(root/"analytics_routes_test.go").write_text("".join(tests))
