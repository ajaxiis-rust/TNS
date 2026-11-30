# Architecture

## Package Dependency Diagram

```mermaid
%%{init: {'flowchart': {'defaultRenderer': 'elk'}}}%%
flowchart LR
    n0["internal"]
    n1["golang.org/x/text"]
    n2["cmd"]
    n3["github.com/AlexMaxy/gomorphy"]
    n4["modernc.org/sqlite"]
    n0 --> n1
    n0 --> n4
    n2 --> n3
```

## Package Coupling

Sorted by instability (1.0 = maximally unstable, 0.0 = maximally stable).

_No coupling data available._

## Topological Layers

Packages grouped by fan-out (0 = foundation/stable, higher = more dependent).

| Layer (fan-out) | Packages |
|-----------------|----------|

