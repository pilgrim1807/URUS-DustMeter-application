load(
    "@bazel_tools//tools/build_defs/repo:utils.bzl",
    "patch",
    "read_netrc",
    "use_netrc",
)

def _impl(ctx):
    all_urls = []
    if ctx.attr.urls:
        all_urls = ctx.attr.urls
    if ctx.attr.url:
        all_urls = [ctx.attr.url] + all_urls

    auth = _get_auth(ctx, all_urls)

    download_info = ctx.download_and_extract(
        all_urls,
        "",
        ctx.attr.sha256,
        ctx.attr.type,
        ctx.attr.strip_prefix,
        canonical_id = ctx.attr.canonical_id,
        auth = auth,
        integrity = ctx.attr.integrity,
    )

    patch(ctx, auth = auth)

    build_file_content = ctx.read(ctx.attr.build_file)
    for key, value in ctx.attr.variables.items():
        build_file_content = build_file_content.replace("${{" + key + "}}", value)

    ctx.file("BUILD.bazel", content = build_file_content)

http_archive_gen = repository_rule(
    implementation = _impl,
    attrs = {
        # almost all parameters from http_archive is supported
        "url": attr.string(),
        "urls": attr.string_list(),
        "sha256": attr.string(),
        "integrity": attr.string(),
        "netrc": attr.string(),
        "auth_patterns": attr.string_dict(),
        "canonical_id": attr.string(),
        "strip_prefix": attr.string(),
        "type": attr.string(),
        "patches": attr.label_list(default = []),
        "remote_patches": attr.string_dict(default = {}),
        "remote_patch_strip": attr.int(default = 0),
        "patch_tool": attr.string(default = ""),
        "patch_args": attr.string_list(default = ["-p0"]),
        "patch_cmds": attr.string_list(default = []),
        "build_file": attr.label(
          mandatory = True,
          allow_single_file = True,
        ),
        # and brand new parameter for passing variables to generate build files
        "variables": attr.string_dict(default = {}),
    },
)

def http_archive_gen_targets(name, targets, **kwargs):
    for (target, variables) in targets.items():
        if target == "default":
            target_name = name
        else:
            target_name = "%s_%s" % (name, target)

        http_archive_gen(
            name = target_name,
            variables = variables,
            **kwargs,
        )

# source: https://github.com/bazelbuild/bazel/blob/41feb616ae18e21fdba3868e4c298b0b83012f10/tools/build_defs/repo/http.bzl
def _get_auth(ctx, urls):
    if ctx.attr.netrc:
        netrc = read_netrc(ctx, ctx.attr.netrc)
        return use_netrc(netrc, urls, ctx.attr.auth_patterns)

    if "HOME" in ctx.os.environ and not ctx.os.name.startswith("windows"):
        netrcfile = "%s/.netrc" % (ctx.os.environ["HOME"])
        if ctx.execute(["test", "-f", netrcfile]).return_code == 0:
            netrc = read_netrc(ctx, netrcfile)
            return use_netrc(netrc, urls, ctx.attr.auth_patterns)

    if "USERPROFILE" in ctx.os.environ and ctx.os.name.startswith("windows"):
        netrcfile = "%s/.netrc" % (ctx.os.environ["USERPROFILE"])
        if ctx.path(netrcfile).exists:
            netrc = read_netrc(ctx, netrcfile)
            return use_netrc(netrc, urls, ctx.attr.auth_patterns)

    return {}
