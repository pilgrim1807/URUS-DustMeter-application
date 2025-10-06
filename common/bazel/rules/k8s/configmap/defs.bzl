"""Transforms a list of text config files into a single k8s ConfigMap spec"""

def _configmap_impl(ctx):
    out_file = ctx.actions.declare_file(ctx.label.name + ".yaml")

    outs = [out_file]

    args = ctx.actions.args()
    for key in ctx.attr.files:
        args.add("-i", ctx.attr.files[key] + ":" + key.files.to_list()[0].path)

    args.add("-o", out_file.path)
    args.add("-k8s-name", ctx.attr.k8s_name)
    args.add("-k8s-namespace", ctx.attr.k8s_namespace)

    ctx.actions.run(
        mnemonic = "CompileConfigmap",
        executable = ctx.executable._compiler,
        arguments = [args],
        inputs = ctx.files.files,
        outputs = outs,
    )

    return DefaultInfo(files = depset(outs))

configmap = rule(
    implementation = _configmap_impl,
    attrs = {
        "files": attr.label_keyed_string_dict(allow_files = True),
        "k8s_name": attr.string(mandatory = True),
        "k8s_namespace": attr.string(mandatory = True),
        "_compiler": attr.label(
            default = Label("//common/bazel/rules/k8s/configmap/compiler"),
            allow_single_file = True,
            executable = True,
            cfg = "exec",
        ),
    },
)
