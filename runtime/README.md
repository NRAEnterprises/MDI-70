# MDI-M70 reference runtime

This package is the first executable orchestration slice for the MDI-M70
design. It currently defines validated payloads and an append-only in-memory
trace store; routing, audit analysis, and reconfiguration gates are added in
separate steps.

It does **not** load, merge, or serve DeepSeek-R1 or Mixtral weights. The
repository contains design documents, not model checkpoints or serving
infrastructure. NATS, Kafka, model APIs, and durable storage are adapter
boundaries for later work.

Trace records keep content pointers rather than raw prompts or private
reasoning. A production adapter must apply its own access controls, retention
policy, and secret redaction before persisting referenced content.

Run the current tests from the repository root:

```sh
python3 -m unittest discover -s tests -v
```
