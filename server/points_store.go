package main

// PointsStore holds the thanks point reads of 017 (specs/017-points-foundation/data-model.md).
// Writes go through CreateRecognition, CancelRecognition and DeleteRecognition, which keep the
// ledger and balances in the same transaction as the recognition (research R1, R3).
// T016 adds the summary and entry reads, T023 the reconciliation read.
type PointsStore interface{}
