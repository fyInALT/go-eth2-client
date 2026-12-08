#!/usr/bin/env python3
"""Independent encoding oracle for our private20-field payload extension.

Requires the unmodified780d3d1f pyspec and its pinned Python environment.
This is encoding evidence only; signatures and proofs are dummy values.
Existing files and roots are immutable. --check never writes.
"""
import argparse
import gzip
import hashlib
import importlib
import json
import os
from pathlib import Path

HERE = Path(__file__).resolve().parent
REVISION = "780d3d1f6f2d70e54adf277ae124a53b95011bc2"

def freeze(path, data, check):
    if path.exists():
        if path.read_bytes() != data:
            raise ValueError("Refusing to replace frozen private oracle: " + str(path))
    elif check:
        raise ValueError("Missing private oracle: " + str(path))
    else:
        path.write_bytes(data)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true")
    args = parser.parse_args()
    source = Path(os.environ["PQ022_SPEC_ROOT"]).resolve()
    from ssz.container import Container, ProgressiveContainer
    from ssz.byte_arrays import ByteList
    report = {"revision": REVISION, "scope": "private20-field extension; encoding-only", "presets": {}}
    for preset in ["minimal", "mainnet"]:
        spec = importlib.import_module("eth_consensus_specs.pq." + preset)
        if not Path(spec.__file__).resolve().is_relative_to(source):
            raise ValueError("Imported a different reference source")
        fields = {name:field.annotation for name,field in spec.ExecutionPayload.model_fields.items()}
        if len(fields) != 19 or int(spec.XMSS_SIGNATURE_SIZE) !=1556:
            raise ValueError("Unexpected reference schema")
        proof_type = type("DependencyProof", (ByteList,), {"LIMIT":1048576})
        fields["dependency_proof"] = proof_type
        payload = type("PrivatePayload", (ProgressiveContainer,), {"__annotations__":fields,"ACTIVE_FIELDS":(1,)*20})
        fields = {name:field.annotation for name,field in spec.ExecutionPayloadEnvelope.model_fields.items()}
        fields["payload"] = payload
        envelope = type("PrivateEnvelope", (ProgressiveContainer,), {"__annotations__":fields,"ACTIVE_FIELDS":(1,)*5})
        signed = type("PrivateSignedEnvelope", (Container,), {"__annotations__":{"message":envelope,"signature":spec.XMSSSignature}})
        cases = {}
        for label, proof in [("empty",b""),("proof", bytes(range(251))*7)]:
            value = signed(message=envelope(payload=payload(dependency_proof=proof_type(data=proof))))
            value.signature = spec.XMSSSignature(bytes([0x34,0x12,0,0])+bytes(1552))
            raw = value.encode_bytes()
            if signed.decode_bytes(raw).encode_bytes()!=raw:
                raise ValueError("Invalid private construction")
            compressed = gzip.compress(raw,mtime=0)
            file = preset+"/PrivateSignedEnvelope."+label+".ssz.gz"
            freeze(HERE/file,compressed,args.check)
            cases[label] = {"file":file,"sha256":hashlib.sha256(raw).hexdigest(),"length":len(raw),
              "root":"0x"+value.hash_tree_root().hex(),"message_root":"0x"+value.message.hash_tree_root().hex(),
              "proof":"0x"+proof.hex(),"leaf":4660}
        report["presets"][preset] = cases
    freeze(HERE/"private-schema.json",(json.dumps(report,indent=2)+"\n").encode(),args.check)
    print(json.dumps({"private_vectors":4,"check":args.check}))

if __name__ == "__main__":
    main()
