def _impl(ctx):
    if ctx.attr.dst[-1] == "/":
        fail('destination name must not end with "/"')

    name = ctx.attr.name
    script = ctx.actions.declare_file(name + ".build")
    input = ctx.file.src
    signer_file = ctx.attr.signer_target[DefaultInfo].files_to_run.executable
    output = ctx.actions.declare_file(ctx.attr.dst)

    inputs = [
        input,
        signer_file,
    ]

    cmd = "#!/bin/bash\n\n"
    cmd += "set -euo pipefail\n\n"

    if ctx.attr.key_env:
        cmd += "export SIGNATURE_KEY=\"%s\"\n\n" % ctx.configuration.default_shell_env[ctx.attr.key_env]

    cmd += signer_file.path

    if ctx.attr.key_env:
        cmd += " -key-env=SIGNATURE_KEY"

    if ctx.file.key_file:
        inputs.append(ctx.file.key_file)
        cmd += " -key-file=%s" % ctx.file.key_file.path

    cmd += " %s" % input.path
    cmd += " " + output.path

    ctx.actions.write(
        output = script,
        content = cmd,
        is_executable = True
    )

    ctx.actions.run(
        inputs = inputs,
        outputs = [output],
        executable = script,
    )

    return [DefaultInfo(
        files=depset([output]),
    )]

_sign_artifact = rule(
    attrs = {
        "src": attr.label(
            allow_single_file = True,
            mandatory = True,
            doc = "source file (label)",
        ),
        "dst": attr.string(
            mandatory = True,
            doc = "target file (string)",
        ),
        "key_file": attr.label(
            allow_single_file = True,
            mandatory = False,
            doc = "private key file (label)",
        ),
        "key_env": attr.string(
            mandatory = False,
            doc = "private key environment variable (string)",
        ),
        "signer_target": attr.label(
            default = Label("//projects/cicd/cmd/tools/artefact-signer"),
            cfg = "target",
            executable = True,
        ),
    },
    implementation = _impl,
    doc = "Generate file signature."
)

def sign(name, src, dst, key_file = None, key_env = ""):
    _sign_artifact(
        name = name,
        src = src,
        dst = dst,
        key_file = key_file,
        key_env = key_env,
    )
