## 16.11.1 (2024-04-24)

### Removed (3 changes)

- [Remove GetConnectedAgents gRPC service](gitlab-org/security/cluster-integration/gitlab-agent@2f349b55ad3b1473d11a477f49ea61e72e584b91)
- [Remove deprecated gRPC services](gitlab-org/security/cluster-integration/gitlab-agent@deaaa02c20861140917c184b30ec10fcf1ae3c8c)
- [Remove `ca-cert-file` CLI option in agentk](gitlab-org/security/cluster-integration/gitlab-agent@c5ee86f8c38171f20a6347eabff358361b85e657)

### Other (1 change)

- [Introduce support for VERSION file](gitlab-org/security/cluster-integration/gitlab-agent@19674f3d5a629086abafa2ec93922c2818ef8139)

## 16.11.0 (2024-04-17)

### Added (1 change)

- [Opt-out option for Flux receiver creation](gitlab-org/cluster-integration/gitlab-agent@81485a3c96ec78b9fb1d96b053669fb467b6fa65)

### Changed (4 changes)

- [Tune Redis COUNT modifier for HSCAN](gitlab-org/cluster-integration/gitlab-agent@2cda802f2e292751aab4ed169ff6961b9281ac54)
- [Only reconcile GitRepository and Receiver when spec changes](gitlab-org/cluster-integration/gitlab-agent@389c01c15c21c1cb1801a5a121d696fc9d8a2890)
- [ScanAndGC -> independent Scan + GC](gitlab-org/cluster-integration/gitlab-agent@49938bd26b220dadd4da9644eb278e01e8b0fe23)
- [Update dependency trivy-k8s-wrapper to v0.2.15](gitlab-org/cluster-integration/gitlab-agent@acce190f70c52c701f1d64248305af47ed1023b3)

### Fixed (4 changes)

- [Stop erroring out when OWN_PRIVATE_API_HOST is not set](gitlab-org/cluster-integration/gitlab-agent@fad847403ffe99cf1cd7df0d6656a40a1737d2e0)
- [Fix garbage collection for keys registered with SetEX](gitlab-org/cluster-integration/gitlab-agent@3fd1c3df686fc07db7fba0ab98c3bf6a7490703b)
- [Fix KAS shutdown issue](gitlab-org/cluster-integration/gitlab-agent@9ace31f290dbef83724abb48d3665cf80f41a083)
- [Don't panic if module exits when config channel is closed](gitlab-org/cluster-integration/gitlab-agent@04d8e67a63c900e68e6aa5bd0f162d20ac3bc643)

## 16.10.4 (2024-04-24)

### Removed (3 changes)

- [Remove GetConnectedAgents gRPC service](gitlab-org/security/cluster-integration/gitlab-agent@2f349b55ad3b1473d11a477f49ea61e72e584b91)
- [Remove deprecated gRPC services](gitlab-org/security/cluster-integration/gitlab-agent@deaaa02c20861140917c184b30ec10fcf1ae3c8c)
- [Remove `ca-cert-file` CLI option in agentk](gitlab-org/security/cluster-integration/gitlab-agent@c5ee86f8c38171f20a6347eabff358361b85e657)

### Other (1 change)

- [Introduce support for VERSION file](gitlab-org/security/cluster-integration/gitlab-agent@19674f3d5a629086abafa2ec93922c2818ef8139)

## 16.9.6 (2024-04-24)

### Removed (3 changes)

- [Remove GetConnectedAgents gRPC service](gitlab-org/security/cluster-integration/gitlab-agent@2f349b55ad3b1473d11a477f49ea61e72e584b91)
- [Remove deprecated gRPC services](gitlab-org/security/cluster-integration/gitlab-agent@deaaa02c20861140917c184b30ec10fcf1ae3c8c)
- [Remove `ca-cert-file` CLI option in agentk](gitlab-org/security/cluster-integration/gitlab-agent@c5ee86f8c38171f20a6347eabff358361b85e657)

### Other (1 change)

- [Introduce support for VERSION file](gitlab-org/security/cluster-integration/gitlab-agent@19674f3d5a629086abafa2ec93922c2818ef8139)
