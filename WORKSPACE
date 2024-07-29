workspace(name = "gitlab_k8s_agent")

load("@bazel_tools//tools/build_defs/repo:http.bzl", "http_archive")

http_archive(
    name = "com_github_bufbuild_protovalidate",
    strip_prefix = "protovalidate-0.7.1",
    integrity = "sha256-zLOVLDg5fSy1P+hBr2awX8AS3Rf6dUy+NdmrtUfN+S0=",
    url = "https://github.com/bufbuild/protovalidate/archive/refs/tags/v0.7.1.tar.gz",
    repo_mapping = {
        "@com_google_protobuf": "@protobuf",
    },
)
