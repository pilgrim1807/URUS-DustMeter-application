load("@io_bazel_rules_docker//container:container.bzl", "container_image", "container_layer")
load("//common/bazel/rules/docker:run.bzl", "container_run_build")
load("@bazel_tools//tools/build_defs/pkg:pkg.bzl", "pkg_tar")

def _impl(ctx):
    srcs = []
    for f in ctx.files.srcs:
        srcs = srcs + [f.basename]

    parts = [
        "#!/usr/bin/env bash",
        "set -euo pipefail",
        "cd /build",
    ]

    for var_name in ["COMMIT_COUNTER", "COMMIT_YEAR", "COMMIT_MONTH", "COMMIT_DATE", "COMMIT_TIMESTAMP"]:
        parts.append(
            "{var_name}=$(grep -E '^{var_name}' '{info_file}' '{version_file}' | cut -d' ' -f2 || echo '\\verb|{var_name}|')".format(
                var_name = var_name,
                info_file = ctx.info_file.short_path,
                version_file = ctx.version_file.short_path,
            ),
        )

    buildscript = [
        "pandoc",
        "-o %s" % ctx.attr.output,
        "--pdf-engine=xelatex",
        "--template=\"%s\"" % ctx.attr.template,
        "--shift-heading-level-by=-1",
    ]

    for key, value in ctx.attr.variables.items():
        buildscript.append(
            "--variable=%s:\"%s\"" % (key, value),
        )

    buildscript = buildscript + srcs

    parts.append(" ".join(buildscript))

    ctx.actions.write(
        ctx.outputs.out,
        "\n".join(parts),
        is_executable = True,
    )

    return [DefaultInfo(
        files = depset([ctx.outputs.out, ctx.info_file, ctx.version_file]),
    )]

_pandoc_build = rule(
    attrs = {
        "srcs": attr.label_list(
            allow_files = True,
            mandatory = True,
            doc = "source files (labels), e.g. file.md",
        ),
        "output": attr.string(
            mandatory = True,
            doc = "Resulting file outputs",
        ),
        "variables": attr.string_dict(
            allow_empty = True,
            default = {},
            doc = "variables dictionary for pandoc",
            mandatory = False,
        ),
        "template": attr.string(
            doc = "template for pandoc",
            mandatory = True,
        ),
        "out": attr.output(
            doc = "output build file",
            mandatory = True,
        ),
    },
    implementation = _impl,
    doc = "Build build.sh for pandoc in docker",
)

def pandoc(
        name,
        srcs,
        out,
        template,
        assets = [],
        variables = {},
):
    """A macro around _pandoc_build rule"""

    _pandoc_build(
        name = "pandoc_build_%s" % name,
        srcs = srcs,
        variables = variables,
        output = out,
        template = template,
        out = "build_%s.sh" % name,
    )

    container_layer(
        name = "build_layer_%s" % name,
        directory = "/build",
        files = [
            ":pandoc_build_%s" % name,
        ],
    )

    pkg_tar(
        name = "assets_tar_%s" % name,
        srcs = assets,
        mode = "0644",
        strip_prefix = ".",
        package_dir = "/",
    )

    container_layer(
        name = "files_layer_%s" % name,
        directory = "/build",
        files = [
            "//common/docs/assets",
            "//common/docs/templates",
        ] + srcs,
        tars = [
            ":assets_tar_%s" % name,
        ],
    )

    container_image(
        name = "pandoc_with_files_%s" % name,
        base = "//infra/tools/pandoc:pandoc",
        layers = [
            "build_layer_%s" % name,
            "files_layer_%s" % name,
        ],
    )

    container_run_build(
        name = name,
        commands = [
            "/build/build_%s.sh" % name,
        ],
        extract_file = "/build/%s" % out,
        directory = "/build",
        image = ":pandoc_with_files_%s.tar" % name,
    )
