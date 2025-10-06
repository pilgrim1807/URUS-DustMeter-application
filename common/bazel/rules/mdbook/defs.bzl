def _mdbook_impl(ctx):
    book_root_path = sorted([f.dirname for f in ctx.files.srcs])[0]
    build_dir_out = ctx.actions.declare_directory(ctx.label.name)

    outs = [build_dir_out]

    args = ctx.actions.args()
    args.add("-i", book_root_path)
    args.add("-o", build_dir_out.path)

    ctx.actions.run(
        mnemonic = "BuildMDBook",
        executable = ctx.executable._compiler,
        arguments = [args],
        inputs = ctx.files.srcs,
        outputs = outs,
        env = {
            "RUST_LOG": "info",
        },
    )

    return [DefaultInfo(files = depset(outs))]

mdbook = rule(
    implementation = _mdbook_impl,
    attrs = {
        "srcs": attr.label_list(allow_files = True),
        "_compiler": attr.label(
            default = Label("//common/bazel/rules/mdbook/compiler"),
            allow_single_file = True,
            executable = True,
            cfg = "exec",
        ),
    },
)
