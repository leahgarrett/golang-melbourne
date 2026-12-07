#!/usr/bin/env bash
# Creates or updates the label set. Run once after the repo is on GitHub:
#   bash .github/labels.sh
set -euo pipefail
label() { gh label create "$1" --color "$2" --description "$3" --force; }

label talk-proposal  00ADD8 "Someone is offering a talk"
label topic-request  5DC9E2 "Someone would like a talk on this"
label host-offer     FDDD00 "Venue or sponsor offer"

label proposed       EDEDED "Talk offered, not yet scheduled"
label scheduled      0E8A16 "Talk has a date"
label "done – add your resources" 7B61FF "Talk given: please PR your slides and links into talks/"

label beginner       C2E0C6 "Level"
label intermediate   FEF2C0 "Level"
label advanced       F9D0C4 "Level"
label lightning      D4C5F9 "5–10 minute talk"
label standard       BFD4F2 "20–30 minute talk"

label "good first issue" 7057FF "Small, well-defined: a good first contribution"
