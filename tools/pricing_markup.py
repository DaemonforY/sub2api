#!/usr/bin/env python3
"""Build a pricing override file that marks OpenAI text models up by a factor.

The synced model catalog (data/model_pricing.json) holds list prices. This
script writes a `pricing.override_file` patch in which every cost field of the
OpenAI text models (gpt-*, o1/o3/o4*, codex-*; chat or responses mode, no
audio/realtime/image/tts/transcribe) is the catalog value times --factor.
Entries already present in --base (hand-made patches such as the gpt-5.6-sol
promotion) are taken as the base price for that model before marking up.

The override holds absolute prices, so rerun this script after the catalog
adds an OpenAI model or changes a price; otherwise that model bills at 1.0x.

Usage:
  python3 tools/pricing_markup.py --catalog model_pricing.json \
      --base base_overrides.json --factor 1.2 --out overrides.json
"""
import argparse
import json
import re

TEXT_MODES = {"chat", "responses"}
NAME_RE = re.compile(r"^(gpt-|o1|o3|o4|codex)")
EXCLUDE_RE = re.compile(r"audio|realtime|image|tts|transcribe|search-preview|dall-e|embedding")


def is_openai_text_model(name, entry):
    return (
        isinstance(entry, dict)
        and entry.get("litellm_provider") == "openai"
        and entry.get("mode") in TEXT_MODES
        and NAME_RE.match(name) is not None
        and EXCLUDE_RE.search(name) is None
    )


def is_cost_field(key, value):
    return "cost" in key and isinstance(value, (int, float)) and not isinstance(value, bool)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--catalog", required=True)
    ap.add_argument("--base", help="existing hand-made override patches (applied before the markup)")
    ap.add_argument("--factor", type=float, required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()

    catalog = json.load(open(args.catalog))
    base = json.load(open(args.base)) if args.base else {}
    out = {}

    for name, patch in base.items():
        out[name] = dict(patch)

    for name, entry in sorted(catalog.items()):
        if not is_openai_text_model(name, entry):
            continue
        merged = dict(entry)
        merged.update(base.get(name, {}))
        marked = {k: round(v * args.factor, 15) for k, v in merged.items() if is_cost_field(k, v)}
        if marked:
            out.setdefault(name, {}).update(marked)

    with open(args.out, "w") as f:
        json.dump(out, f, indent=2, sort_keys=True)
        f.write("\n")
    marked_count = sum(1 for n in out if n in catalog and is_openai_text_model(n, catalog[n]))
    print(f"wrote {len(out)} entries ({marked_count} OpenAI text models x{args.factor}) to {args.out}")


if __name__ == "__main__":
    main()
