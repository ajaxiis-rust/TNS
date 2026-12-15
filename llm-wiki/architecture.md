# Architecture

## Package Dependency Diagram

```mermaid
%%{init: {'flowchart': {'defaultRenderer': 'elk'}}}%%
flowchart LR
    n0["cmd"]
    n1["github.com/AlexMaxy/gomorphy"]
    n2["internal"]
    n3["modernc.org/sqlite"]
    n4["golang.org/x/text"]
    n0 --> n1
    n2 --> n3
    n2 --> n4
```

## Package Coupling

Sorted by instability (1.0 = maximally unstable, 0.0 = maximally stable).

_No coupling data available._

## Topological Layers

Packages grouped by fan-out (0 = foundation/stable, higher = more dependent).

| Layer (fan-out) | Packages |
|-----------------|----------|

