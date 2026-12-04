# Post-quantum protocol rollout

SoHoLINK can enroll Ed25519 and ML-DSA-65 protocol keys. Existing nodes and
operators keep their enrolled signature suite. Every live verification uses
the registered key and its suite. A failed verification does not fall back to
the other suite.

## Operator and node keys

The operator onboarding API accepts seven distinct base64-encoded raw keys
with algorithm `ml-dsa-65`. An ML-DSA-65 public key is 1,952 bytes before
base64 encoding. For each authenticated request, put the base64 JSON metadata
with empty `sig0` and `sig1` fields in `X-SohoCloud-Operator`. Send the two
base64 signatures in `X-SohoCloud-Operator-Signature-0` and
`X-SohoCloud-Operator-Signature-1`. Each signature header occupies 4,412 bytes
before HTTP framing. Check both per-field and total header limits on every
proxy path. Detached headers also work on GET routes without a body.

The existing SPIFFE and operator-bound node enrollment APIs accept algorithm
`ml-dsa-65`. First-write-wins still applies. Reusing an existing identity
requires an authorized key migration. An already active operator upgrades all
seven keys together. To start, call `POST /operators/{id}/keyset-upgrade`
with a JSON object containing `authorization` (an operator transmission
with the two Ed25519 signatures) and `public_keys` (seven base64-encoded
ML-DSA-65 public keys in index order). Sign the protocol's
`KeysetUpgradeBytes` payload for the intended coordinator. Use the existing
live sequence window and a fresh timestamp and nonce. The authorization's
fields are `OperatorID`, `TsUnixNano`, `Nonce`, `Seq`, `Algo`,
`Idx0`, `Idx1`, `Sig0`, and `Sig1`. Byte fields are base64.

The response contains a fresh run ID and Suite A and B challenges. Answer
those challenges with the staged ML-DSA-65 keys through
`POST /operators/{id}/conformance/{run}/submit`. SoHoLINK runs Suite C and
switches live authentication only if all suites pass and the outgoing
keyset still matches the authorization. Until then, the existing keyset
stays live. A change to that keyset during conformance requires a new
authorization and run. After the swap, continue the same live sequence;
the operator ID, replay history, and old key records are preserved.

## Coordinator signing

Distribute the new ML-DSA-65 coordinator public key and its suite to every
consumer through the existing trusted configuration channel. Upgrade all
clients before changing the coordinator signer, including clients that read
fee declarations. The protocol dependency also includes wire changes made
since the prior v0.1.0 pin.

Set the same `COORDINATOR_MLDSA65_SEED` in the orchestrator and governance
processes using the deployment secret store, and remove
`COORDINATOR_SIGNING_KEY` from those two processes. The seed is 32 bytes
encoded as 64 hex characters. Both commands reject conflicting settings.
Publish a new fee declaration with a higher sequence and a later effective
time at microsecond precision. The ML-DSA-65 dispatcher checks the new fee
signature before moving scheduled jobs to dispatched.

The SoHoLINK review branch pins the exact protocol change from its fork so CI
can exercise both sides. Replace the temporary fork pin with the approved
upstream module version before merging.

## TLS key agreement

Go SPIFFE endpoints and the direct NGINX TLS template explicitly enable
`X25519MLKEM768`. The NGINX template requires OpenSSL 3.5 or newer.
Traditional groups remain available for older clients. Confirm that upgraded
clients negotiate the hybrid group, including a hybrid-only handshake, at
each TLS termination point. The Cloudflare edge and tunnel are configured
separately from the direct NGINX template.

This changes TLS key agreement. SPIFFE certificate signing and the
Cloudflare-managed certificate chain each have their own migration.
