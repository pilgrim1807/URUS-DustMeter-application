"""Tool for extract archives"""
load("//common/bazel/rules/runfiles:defs.bzl", "runfiles")

def _impl(ctx):
    out_folder = [ctx.bin_dir.path]
    prefix, sep, _ = ctx.build_file_path.rpartition("/")
    if not prefix:
        out_folder.append(sep)
    else:
        out_folder.append(prefix.rstrip("/"))
    out_folder.append(ctx.label.name)

    output_dir = "/".join(out_folder)

    outputs = []
    for out in ctx.attr.output_files:
        outputs.append(ctx.actions.declare_file(ctx.label.name + "/" + out))
    for out in ctx.attr.output_dirs:
        outputs.append(ctx.actions.declare_directory(ctx.label.name + "/" + out))
    if not outputs:
        outputs.append(ctx.actions.declare_directory(ctx.label.name))

    ctx.actions.run(
        executable = ctx.executable._extract_exe_host,
        arguments = [ctx.file.src.path, output_dir, " ".join(ctx.attr.exclude_files)],
        mnemonic = "Extract",
        progress_message = "Extracting %s" % ctx.file.src.short_path,
        use_default_shell_env = True,
        inputs = [ctx.file.src],
        outputs = outputs,
    )

    return [
        DefaultInfo(
            runfiles = runfiles.collect(ctx = ctx),
            files = depset(outputs),
        ),
    ]

extract = rule(
    attrs = {
        "src": attr.label(
            doc = "Archive file that contains named files.",
            allow_single_file = [
                ".deb",
                ".dmg",
                ".tar",
                ".tar.bz2",
                ".tbz2",
                ".tar.gz",
                ".tgz",
                ".tar.Z",
                ".zip",
            ],
            mandatory = True,
        ),
        "output_files": attr.string_list(
            default = [],
        ),
        "output_dirs": attr.string_list(
            default = [],
        ),
        "exclude_files": attr.string_list(),
        "_extract_exe_host": attr.label(
            doc = """Executable to extract files if extract = build.
                    Should accept three positional parameters:
                      archive out_dir strip_prefix""",
            allow_files = True,
            cfg = "host",
            default = Label("//common/bazel/rules/extract:extract.sh"),
            executable = True,
        ),
    },
    implementation = _impl,
)
