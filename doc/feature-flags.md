# Feature Flags

Historically, the GitLab Agent for Kubernetes and specifically in KAS
we used the boring approach of having environment variable based feature flags.
This has various limitations, like:

- requires a KAS configuration change to change a feature flag.
- requires a KAS restart for a changed feature flag to take affect.
- only allows KAS-wide feature flags.
- only allows global feature flags, no actor support
- only allows fully rolled out feature flags, no percentage-based rollouts.

This document as it is right now serves as a proposal for how to implement
a first iteration of improved feature flagging that addresses most of the
aforementioned limitations.
Once an implementation for this is in place, this document must be rephrased
to match that implementation.

## Goals

- feature flags in KAS.
- feature flags can be changed with the same feature flagging infrastructure
  as Rails uses (see [development guide](https://docs.gitlab.com/development/feature_flags/)).
- feature flags changes do not require a KAS restart.
- feature flags consider the actor (project or group).
- feature flags support percentage-based rollouts.

## Non-Goals

- feature flags evaluated in agents (e.g. `agentk`).
- feature flags with an actor scope. Agents don't have identities yet.
  Also see the [future iterations section](#future-iterations).

## Defining feature flags

- feature flags must be defined in Rails with the `gitlab_kas_` prefix.
- feature flags must be defined in KAS (reference how-to here, when implementation is ready).

## Retrieving feature flags

- feature flags should no be cached in KAS to properly support percentage-based rollouts.
  However, sometimes we still have to cache - in these cases, make sure the cache
  is relatively short (under 5 minutes) and is legitimate (e.g. for performance reasons).
- feature flags can be returned as part of KAS-specific REST API response headers.
  This applies to all REST API endpoints where it makes sense, no need to return them
  prematurely for all of them.
- feature flags can be sent as part of `rails -> kas` gRPC requests in their metadata section.

## Testing feature flags

- feature flags must be tested. That is, code that relies on a feature flag should
  enable both cases, when the feature flag is enabled and disabled.
- by default the test suite is ran with all feature flags enabled.

## Process

- each feature flag must have an associated rollout issue.
- the feature flag rollout should happen according to the rollout issue
  and communicated with the team in `#f_agent_for_kubernetes`.

## Future iterations

- consider adding an explicit endpoint to actively retrieve feature flags.
  This will be useful for feature flags that need to be known at KAS startup
  or feature flags for background processes or where KAS doesn't communicate
  with Rails at all.
- consider agent-based rollouts.
