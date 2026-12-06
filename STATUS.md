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
