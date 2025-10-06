_tar_filetype = [".tar"]

def _impl(ctx):
    name = ctx.attr.name
    script = ctx.actions.declare_file(name + ".build")
    tarcat = ctx.attr._tarcat[DefaultInfo].files_to_run.executable

    tar2sqfs = None
    for f in ctx.attr._tar2sqfs[DefaultInfo].files.to_list():
        if f.basename == "tar2sqfs":
            tar2sqfs = f

    if tar2sqfs == None:
        fail("can't finde tar2sqfs")

    inputs = " ".join(["\"" + f.path + "\"" for f in ctx.files.tars])
    output = ctx.actions.declare_file(name + ".squashfs")

    cmd = "#!/bin/bash\n\n"
    cmd += "set -euo pipefail\n\n"
    cmd += tarcat.path + " " + inputs
    cmd += " | "
    cmd += tar2sqfs.path + " -s -q -f " + output.path
    cmd += "\n"

    ctx.actions.write(
        output = script,
        content = cmd,
        is_executable = True,
    )

    ctx.actions.run(
        inputs = ctx.files.tars,
        outputs = [output],
        tools = [tarcat, tar2sqfs],
        executable = script,
    )

    return [DefaultInfo(
        files = depset([output]),
    )]

_tar2sqfs = rule(
    attrs = {
        "tars": attr.label_list(
            allow_files = _tar_filetype,
            mandatory = False,
            cfg = "target",
            doc = """Input tar files list.

            A list of tar files whose content should be merged and converted to squashfs.""",
        ),
        "_tarcat": attr.label(
            default = Label("//projects/cicd/cmd/tools/tarcat"),
            cfg = "target",
            executable = True,
        ),
        "_tar2sqfs": attr.label(
            default = Label("@squashfs-tools-ng//:configure_make_squashfs_tools_ng")
        ),
    },
    implementation = _impl,
    doc = "Convert tar archives to squashfs.",
)

def tar2sqfs(name, tars):
    _tar2sqfs(name = name, tars = tars)
