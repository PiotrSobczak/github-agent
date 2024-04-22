# Release Process

The `gitlab-agent` project supports [Managed Versioning](https://gitlab.com/gitlab-org/release/docs/-/tree/master/components/managed-versioning).
However, there are a few special things:

- Only KAS is released using [release-tools](https://gitlab.com/gitlab-org/release-tools).
- Agentk is released using the canonical [`gitlab-org/cluster-integration/gitlab-agent`](https://gitlab.com/gitlab-org/cluster-integration/gitlab-agent) project.
- GitLab Agent Helm Chart is released using the canonical [`gitlab-org/charts/gitlab-agent`](https://gitlab.com/gitlab-org/charts/gitlab-agent) project.

Managed Versioning was introduced in the context of https://gitlab.com/gitlab-com/gl-infra/delivery/-/issues/19960.

## Releasing a pre-release (alpha, beta and release candidates)

The `gitlab-agent` maintainers are responsible to release and deliver pre-releases using the following process:

1. Bump the version in the [`/VERSION`](./VERSION) file to the version you want to release
1. Create, go through the review process and eventually merge a Merge Request with that version bump.
1. Create a tag with the format `v<VERSION>` (where `VERSION` is what is in the `./VERSION` file)
   in the canonical [`gitlab-org/cluster-integration/gitlab-agent`](httsp://gitlab.com/gitlab-org/cluster-integration/gitlab-agent) project.
1. Review and merge the Merge Request created by the renovate bot in the canonical GitLab project.
   *(the Merge Request is automatically assigned to the [KAS Version Maintainers](https://gitlab.com/groups/gitlab-org/maintainers/kas-version-maintainers/-/group_members?with_inherited_permissions=exclude) and labeled with `~KAS`)*
1. [Release the GitLab Agent Helm Chart](#release-the-gitlab-agent-helm-chart).

The issue https://gitlab.com/gitlab-com/gl-infra/delivery/-/issues/20132 addresses the continuous release of KAS to production.

## Releasing a milestone release

The release managers of the milestone release are responsible to release milestone releases of KAS.

We are currently missing integration of the agentk and GitLab Agent Helm Chart releases.
This should be addressed in the context of https://gitlab.com/gitlab-com/gl-infra/delivery/-/issues/20168.

The release managers will create a release branch in the format of `MAJOR-MINOR-stable` on the revision
of the latest release candidate tag. The latest commit on that release branch will be tagged with
the milestone release tag.

## Releasing a bug fix release

Same as [releasing a milestone release](#releasing-a-milestone-release).

## Releasing a security release

The release managers of a security release are responsible to release a security release of KAS.

The release managers will create the release branches and tags in the
[security mirror](https://gitlab.com/gitlab-org/security/cluster-integration/gitlab-agent/).
Once the release assets are available they will sync back these changes to the canonical repository.

## Release the GitLab Agent Helm Chart

The GitLab Agent Helm Chart is not yet part of Managed Versioning.

The issue https://gitlab.com/gitlab-com/gl-infra/delivery/-/issues/20169 proposes to include the GitLab Agent Helm Chart into
Managed Versioning process.

1. Review and merge the Merge Request created by the renovate bot to update the `appVersion` in the canonical [GitLab Agent Helm Chart](https://gitlab.com/gitlab-org/charts/gitlab-agent) project.
1. Bump `version` according to semantic versioning. For a GitLab milestone release, this will generally be the minor version.
1. Push a tag `vX.Y.Z` where `X.Y.Z` is the `version` in `Chart.yaml`.

## References

- [Example renovate MR for the `GITLAB_KAS_VERSION` file](https://gitlab.com/gitlab-org/gitlab/-/merge_requests/111845)
- [List of bot-created MRs](https://gitlab.com/gitlab-org/gitlab/-/merge_requests?scope=all&state=all&label_name[]=group%3A%3Aenvironments&author_username=gitlab-dependency-update-bot)
- [Bot configuration](https://gitlab.com/gitlab-org/frontend/renovate-gitlab-bot/-/blob/main/renovate/gitlab/version-files.config.js)
- [Dependency dashboard](https://gitlab.com/gitlab-org/gitlab/-/issues/390663)

## Troubleshooting

### Image with desired tag is not on `dev.gitlab.org`

The image deployed to `dev.gitlab.org` is built within the pipeline of the
[security images project](https://gitlab.com/gitlab-org/security/charts/components/images) in a 3 hour frequency.
The version to built is taken from the [`GITLAB_KAS_VERSION`](https://gitlab.com/gitlab-org/gitlab/-/blob/master/GITLAB_KAS_VERSION).

### Image Pull Error in gstg / dev cluster

This may happen because the image from `dev.gitlab.org` is not yet synced with the high availability registry,
where the KAS image is eventually pulled from. This registry may lag 1.5-2 hours behind.
This sync happens in the `sync-images-artifact-registry` job of the pipeline in the
[security images project](https://gitlab.com/gitlab-org/security/charts/components/images).
