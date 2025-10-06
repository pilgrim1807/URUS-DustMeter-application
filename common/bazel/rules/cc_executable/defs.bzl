load("@rules_foreign_cc//foreign_cc:providers.bzl", "ForeignCcDepsInfo")
load("//common/bazel/rules/runfiles:defs.bzl", "get_runfiles_bash")

def _impl_cc_executable(ctx):
    out = ctx.actions.declare_file(ctx.attr.name + ".executable")

    # get binary path from output group
    binaries = ctx.attr.src[OutputGroupInfo][ctx.attr.bin]
    if not binaries or len(binaries.to_list()) != 1:
        fail("Expected " + ctx.attr.bin + " binary in srcs OutputGroupInfo")
    binary = binaries.to_list()[0]

    # get all shared libraries paths and files for transitive deps
    shared_libraries_dirs = []
    shared_libraries_files = []

    artifacts = ctx.attr.src[ForeignCcDepsInfo].artifacts.to_list()
    for artifact in artifacts:
        if hasattr(artifact, "gen_dir") and hasattr(artifact, "lib_dir_name"):
            shared_libraries_files.append(artifact.gen_dir)
            shared_libraries_dirs.append(
                "$(rlocation %s)/%s" % (_runfiles_path(ctx, artifact.gen_dir), artifact.lib_dir_name)
            )

    # generate executable
    shared_libraries = ":".join(shared_libraries_dirs)

    args = "${@-}"
    if hasattr(ctx.attr, "args") and len(ctx.attr.args) > 0:
        args = " ".join(ctx.attr.args)

    env_variables = [
        "export LD_LIBRARY_PATH=\"%s\"" % shared_libraries,
        "export DYLD_LIBRARY_PATH=\"%s\"" % shared_libraries,
    ]

    for key, value in ctx.attr.env.items():
        env_variables.append(
            "export %s=\"%s\"" % (key, ctx.expand_location(value, ctx.attr.data)),
        )

    ctx.actions.write(
        output = out,
        content = "\n".join([
            "#!/usr/bin/env bash",
            get_runfiles_bash(),
        ] + env_variables + [
            "exec $(rlocation %s) \"%s\"" % (_runfiles_path(ctx, binary), args),
        ]),
    )

    transitive_files = depset(transitive = [
        depset(ctx.files.src),
        depset(ctx.files._bazel_tools),
        depset(shared_libraries_files),
        depset(ctx.files.data),
    ])

    return DefaultInfo(
        executable = out,
        files = depset([out]),
        runfiles = ctx.runfiles(
            files = [out],
            collect_data = True,
            collect_default = True,
            transitive_files = depset(transitive = [transitive_files]),
        ),
    )

ATTRS = {
    "src": attr.label(mandatory = True),
    "bin": attr.string(mandatory = True),
    "data": attr.label_list(mandatory = False, allow_files = True),
    "env": attr.string_dict(allow_empty = True, default = {}),
    "_bazel_tools": attr.label(
        default = Label("@bazel_tools//tools/bash/runfiles"),
        allow_single_file = True,
    ),
}

cc_executable = rule(
    implementation = _impl_cc_executable,
    attrs = ATTRS,
    executable = True,
)

cc_executable_test = rule(
    implementation = _impl_cc_executable,
    attrs = ATTRS,
    executable = True,
    test = True,
)

def _runfiles_path(ctx, file):
    if file.short_path.startswith("../"):
        return file.short_path[3:]
    else:
        return ctx.workspace_name + "/" + file.short_path
