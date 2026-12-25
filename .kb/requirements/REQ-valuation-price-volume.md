---
title: A day's volume is stored beside its close and replaced with it
status: open
firmness: exploratory
tags:
  - valuation
  - decision:D-94
  - decision:D-161
  - decision:D-273
origin:
  kind: agent
  ref: Author decisions D-94, D-161, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24
  recorded_at: '2026-12-24T18:26:46.641Z'
semantic_text: A price is stored with its day's volume; a price without a volume is stored with none and read with none; a price sent again replaces the volume with the close; a price sent again without a volume has none from then on; a negative volume is refused; the volumes of a range of days are read from the instrument's one source; the migration gives no volume to a price stored before.
rationale: A volume that stays beside another close, or comes from another source, would make a turnover nothing ever had.
semantic_inventory_version: kibi.semantic-inventory.v1
semantic_source_field: semantic_text
semantic_source_hash: 80608ea843cc80ecda6e867cb136b07722869bb425970dbdddf412f95e87079d
semantic_inventory:
  - claim_key: CLAIM-1FC7CD589D669A33
    claim_text: A price is stored with its day's volume
    role: descriptive
    status: missing
    span:
      start: 0
      end: 39
    subjects:
      - valuation.price_volume
  - claim_key: CLAIM-0D18B46BC4839C2A
    claim_text: a price without a volume is stored with none and read with none
    role: descriptive
    status: missing
    span:
      start: 41
      end: 104
    subjects:
      - valuation.price_volume
  - claim_key: CLAIM-F501857819C6E4D2
    claim_text: a price sent again replaces the volume with the close
    role: descriptive
    status: missing
    span:
      start: 106
      end: 159
    subjects:
      - valuation.price_volume
  - claim_key: CLAIM-A2A20E45FC79C730
    claim_text: a price sent again without a volume has none from then on
    role: descriptive
    status: missing
    span:
      start: 161
      end: 218
    subjects:
      - valuation.price_volume
  - claim_key: CLAIM-39758F8D4A01F69B
    claim_text: a negative volume is refused
    role: descriptive
    status: missing
    span:
      start: 220
      end: 248
    subjects:
      - valuation.price_volume
  - claim_key: CLAIM-7DC10AE328A5BDDF
    claim_text: the volumes of a range of days are read from the instrument's one source
    role: descriptive
    status: missing
    span:
      start: 250
      end: 322
    subjects:
      - valuation.price_volume
  - claim_key: CLAIM-0853348503AE3D92
    claim_text: the migration gives no volume to a price stored before
    role: normative
    status: ontology_gap
    span:
      start: 324
      end: 378
    subjects:
      - valuation.price_volume
logic_claims:
  - CLAIM-1FC7CD589D669A33
  - CLAIM-0D18B46BC4839C2A
  - CLAIM-F501857819C6E4D2
  - CLAIM-A2A20E45FC79C730
  - CLAIM-39758F8D4A01F69B
  - CLAIM-7DC10AE328A5BDDF
  - CLAIM-0853348503AE3D92
id: REQ-valuation-price-volume
type: req
---
A price is stored with its day's volume; a price without a volume is stored with none and read with none; a price sent again replaces the volume with the close; a price sent again without a volume has none from then on; a negative volume is refused; the volumes of a range of days are read from the instrument's one source; the migration gives no volume to a price stored before.

## Context

A volume that stays beside another close, or comes from another source, would make a turnover nothing ever had. This requirement is exploratory: it records how the implementation reads the decisions its tags name, for the author to confirm or change.

## Source

Author decisions D-94, D-161, D-273 in section 4 of docs/DESIGN.md, with the coordinator session's brief on the turnover's source, 2026-12-24.