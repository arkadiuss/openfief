---
title: An owner upgrades the core before the bond connector
status: active
origin:
  kind: agent
  ref: docs/DESIGN.md, D-318
  recorded_at: '2027-01-01T11:04:48.000Z'
id: SCEN-core-bond-connector-renamed
type: scenario
---
Given a bond account from a release that named the registry treasury-bonds and a connector of that release, when the core is upgraded and the connector later, then both connectors' deliveries are taken for that account and each lot and coupon is booked once.