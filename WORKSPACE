workspace(name = "gitlab_k8s_agent")

load("@bazel_tools//tools/build_defs/repo:http.bzl", "http_archive")

http_archive(
    name = "com_github_bufbuild_protovalidate",
    integrity = "sha256-tKTVY3cVEligJLk4efGGa4CR5D/VM4PvDuGFQSwa5iw=",
    repo_mapping = {
        "@com_google_protobuf": "@protobuf",
    },
    strip_prefix = "protovalidate-0.8.2",
    url = "https://github.com/bufbuild/protovalidate/archive/refs/tags/v0.8.2.tar.gz",
)
