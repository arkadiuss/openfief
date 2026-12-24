---
title: An older UI can't add a way in through a newer core
status: active
origin:
  kind: agent
  ref: Author decision D-183 as reworded in docs/DESIGN.md (2fed043f), with the coordinator session's brief for the enrolment signature, 2026-12-23
  recorded_at: '2026-12-23T20:33:23.546Z'
id: SCEN-identity-unsigned-calls-refused
type: scenario
---
Given an owner session with a passkey check a moment ago, when a UI calls BeginRegistration with the session, CreateEnrollmentLink or InviteViewer, or finishes a registration a session began before the upgrade, then the core refuses with FAILED_PRECONDITION and a message to update the UI, and stores nothing.