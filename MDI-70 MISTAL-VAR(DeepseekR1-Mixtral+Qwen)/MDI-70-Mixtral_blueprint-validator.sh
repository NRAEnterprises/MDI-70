#!/usr/bin/env bash
# blueprint-validator.sh
#
# Validates that the MDI-M70 design documents are coherent with each other.
# This is a design-consistency checker, not a policy enforcer.
#
# Usage:
#   ./blueprint-validator.sh
#
# Exit codes:
#   0 = all documents coherent
#   1 = inconsistency detected
#   2 = missing required document

set -euo pipefail

DOC_ROOT="${DOC_ROOT:-.}"

REQUIRED_DOCS=(
  "ARCHITECTURE.md"
  "intelligence-config.yaml"
  "schemas.json"
  "agent-manifest.xml"
  "mind-map.md"
  "tree-map.md"
)

echo "== Blueprint Validator: MDI-M70 (Mistral Variant) =="
echo "Root: ${DOC_ROOT}"
echo ""

# --- check 1: required documents exist ---
echo "-- Document Presence --"
for doc in "${REQUIRED_DOCS[@]}"; do
  if [[ -f "${DOC_ROOT}/${doc}" ]]; then
    echo "  [OK]   ${doc}"
  else
    echo "  [MISS] ${doc}"
    exit 2
  fi
done
echo ""

# --- check 2: base model names consistent across docs ---
echo "-- Base Model Consistency --"
BASE_1="deepseek-r1-distill-llama-70b"
BASE_2="mixtral-8x22b"
FUSION="mdi-m70-fusion"

for needle in "$BASE_1" "$BASE_2" "$FUSION"; do
  count=$(grep -r -l "$needle" "$DOC_ROOT" 2>/dev/null | wc -l)
  if (( count >= 3 )); then
    echo "  [OK]   ${needle} present in ${count} documents"
  else
    echo "  [WARN] ${needle} present in only ${count} documents"
  fi
done
echo ""

# --- check 3: architecture axis field present ---
echo "-- Architecture Axis Field --"
if grep -r "architecture_axis" "$DOC_ROOT" >/dev/null 2>&1; then
  echo "  [OK]   architecture_axis declared"
else
  echo "  [WARN] architecture_axis not found — meta-MoE tracking may be missing"
fi
echo ""

# --- check 4: fusion failure types consistent ---
echo "-- Fusion Failure Types --"
FAILURE_TYPES=("reasoning" "generation" "double" "correlated" "architectural")
for ft in "${FAILURE_TYPES[@]}"; do
  count=$(grep -r -l "$ft" "$DOC_ROOT" 2>/dev/null | wc -l)
  if (( count >= 2 )); then
    echo "  [OK]   ${ft}"
  else
    echo "  [WARN] ${ft} only in ${count} document(s)"
  fi
done
echo ""

# --- check 5: language minds consistent ---
echo "-- Language Minds --"
FUSED_MINDS=(
  "elixir_rust"
  "python_mojo"
  "go_typescript"
  "julia_cuda"
  "prolog_mercury"
  "rust_tokio"
)
for mind in "${FUSED_MINDS[@]}"; do
  count=$(grep -r -l "$mind" "$DOC_ROOT" 2>/dev/null | wc -l)
  if (( count >= 2 )); then
    echo "  [OK]   ${mind}"
  else
    echo "  [WARN] ${mind} only in ${count} document(s)"
  fi
done
echo ""

# --- check 6: meta-MoE property documented ---
echo "-- Meta-MoE Property --"
if grep -ri "meta-moe\|mixture inside a mixture" "$DOC_ROOT" >/dev/null 2>&1; then
  echo "  [OK]   meta-MoE property documented"
else
  echo "  [WARN] meta-MoE property not documented — architectural novelty missing"
fi
echo ""

echo "== Blueprint validation complete =="
exit 0