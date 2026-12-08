## Native PQ780d3d1f SDK022 codec namespace

- [ ] Read exact source schema/PTC/progressive indices and preserve historical2404-byte types and roots.
- [ ] Add native1556-byte types/views and select only explicit supported native genesis profiles, without signature padding.
- [ ] Retain profile context across JSON/SSZ/hash/retained reads and reject cross-family bytes.
- [ ] Verify all52 unchanged mainnet/minimal CL/reference fixtures and original regressions, including HTTP and legacy roots.
- [ ] Run full normal/race/lint generation and commit independently before advancing Dora's submodule reference.

# Current private PQ schema integration

- [ ] Add separately typed fe2a31bd containers; preserve historical PQ types and root fixtures.
- [ ] Select the new views only with the exact explicit private consensus profile.
- [ ] Retain execution registration lists and the indexed-attestation proof gap.
- [ ] Generate codecs and verify real CL block/state SSZ byte round trips and roots.
- [ ] Run existing PQ/all/HTTP tests without skips or expected-root changes.
- [ ] Commit source and public regression evidence independently from Dora.

## Private 8288 payload extension

- [x] Read the deployed CL's explicit 20-field private payload and signature verification path.
- [x] Preserve all historical Gloas/PQ definitions and expected roots.
- [x] Add bounded dependency-proof views behind the exact private profile.
- [x] Capture empty and proof-bearing live envelopes, verify their original XMSS signatures with the pinned native SDK, and test exact SSZ/JSON round trips.
- [x] Fix the nonempty transaction JSON allocation panic found by the live fixtures.
- [x] Pass the full module tests and go vet locally.
- [ ] Pass hosted checks and merge the independent client update before advancing Dora.
