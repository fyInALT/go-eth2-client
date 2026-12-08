# Current private PQ schema integration

The stock pq branch cannot decode Lighthouse fe2a31bd's current Heze/PQ layout.
The historical two-layer PQ definitions remain required for devnet-2 and their
fixtures must not change. Implement separate current views and explicitly select
them for pq8288-87000095-sighash-v1, then compare with actual running CL roots.
The source of truth is ethereum/consensus-specs fe2a31bd, particularly the PQ
BeaconBlockBody, BeaconState, ExecutionRequests and IndexedAttestation definitions.
The separately typed views now preserve current block/body, requests, indexed
attestation, envelope and state layouts. Selection requires the exact explicit
private profile; unknown profiles cannot inject the internal codec selector.
Historical PQ definitions and original root expectations remain unchanged.

Actual Lighthouse ff839e84 genesis and four signed blocks are public regression
fixtures. These include nonempty validator/builder preregistrations and real
170,744/204,392-byte attestation proofs. SSZ bytes round-trip exactly, JSON
conversion retains the new layout, and every state/block root matches its
unchanged CL-provided value. All module tests passed locally. Current-profile
HTTP decoding uses the agnostic API and its custom spec snapshot; ordinary
legacy versioned containers remain the historical schema.

Downstream Dora integration and live indexing are still pending. No devnet-3
single-layer cryptographic support is claimed by this codec change.

The live explorer exposed an additional private 8288 payload extension: the
running CL appends dependency_proof as field 19, bounded to 1 MiB, while the
historical payload has 19 fields. A separately typed current payload now retains
that proof behind the exact private selector. Real empty and proof-bearing
envelopes round-trip byte for byte; their message roots were independently
authenticated by verifying the original proposer XMSS signatures with native
SDK revision 17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b. This also exposed and fixed
a JSON allocation panic in named transaction byte slices. Full module tests and
go vet passed. Hosted validation and downstream explorer acceptance remain open.

## Native SDK022 schema audit started

Current fixed XMSSSignatureSize2404 and legacy PTC dimensions do not decode the
new native profile. Extend the existing all-view codec architecture with
separate native signatures/schema and explicit profile context, preserving old
types and roots. No native client completion or whole-network result is claimed.
