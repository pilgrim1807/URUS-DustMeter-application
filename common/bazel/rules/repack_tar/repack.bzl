def _impl(ctx):
    name = ctx.attr.name
    filter = ctx.attr.filter
    remap = ctx.attr.remap
    script = ctx.actions.declare_file(name + ".build")
    repack = ctx.attr._repack[DefaultInfo].files_to_run.executable
    tar = ctx.file.tar
    output = ctx.actions.declare_file(name + ".tar")

    cmd = "#!/bin/bash\n\n"
    cmd += "set -euo pipefail\n\n"
    cmd += repack.path + " -i " + tar.path + " -o " + output.path

    if filter != "":
        cmd += " -filter " + filter
    if remap != "":
        cmd += " -remap " + remap

    cmd += "\n"

    ctx.actions.write(
        output = script,
        content = cmd,
        is_executable = True,
    )

    ctx.actions.run(
        inputs = ctx.files.tar,
        outputs = [output],
        tools = [repack],
        executable = script,
    )

    return [DefaultInfo(
        files = depset([output]),
    )]

_repack_tar = rule(
    attrs = {
        "tar": attr.label(
            allow_single_file = True,
            mandatory = True,
            cfg = "target",
            doc = "Input tar file (label).",
        ),
        "filter": attr.string(),
        "remap": attr.string(),
        "_repack": attr.label(
            default = Label("//projects/cicd/cmd/tools/repack-tar"),
            cfg = "target",
            executable = True,
        ),
    },
    implementation = _impl,
    doc = "Repack tar filtering out and remaping single path.",
)

def repack_tar(name, tar, filter, remap):
    _repack_tar(name = name, tar = tar, filter = filter, remap = remap)
