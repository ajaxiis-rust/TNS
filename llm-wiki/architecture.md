# Architecture

## Package Dependency Diagram

```mermaid
%%{init: {'flowchart': {'defaultRenderer': 'elk'}}}%%
flowchart LR
    n0["internal"]
    n1["modernc.org/sqlite"]
    n2["golang.org/x/text"]
    n3["cmd"]
    n4["github.com/AlexMaxy/gomorphy"]
    n0 --> n1
    n0 --> n2
    n3 --> n4
```

## Package Coupling

Sorted by instability (1.0 = maximally unstable, 0.0 = maximally stable).

_No coupling data available._

## Topological Layers

Packages grouped by fan-out (0 = foundation/stable, higher = more dependent).

| Layer (fan-out) | Packages |
|-----------------|----------|

