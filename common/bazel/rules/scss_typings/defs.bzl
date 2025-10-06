load("@aspect_rules_js//js:libs.bzl", "js_lib_helpers")
load("@aspect_rules_js//js:providers.bzl", "JsInfo", "js_info")

def _impl(ctx):
    outs = []
    outs_data = []
    outs_styles = []

    # validate input
    if (ctx.files.data):
        for f in ctx.files.data:
            if f.path.split(".", -1)[-1] != "scss":
                fail("Only .scss file data are allowed.")

    for f in ctx.files.srcs:
        if f.path.split(".", -1)[-1] != "scss":
            fail("Only .scss file inputs are allowed.")

    # copy dependencies to output
    if (ctx.files.data):
        for f in ctx.files.data:
            out = ctx.actions.declare_file(f.basename, sibling = f)
            outs_data.append(out)

            ctx.actions.run_shell(
                inputs = ctx.files.data,
                outputs = [out],
                command = "cp %s %s" % (f.path, out.path),
                use_default_shell_env = True,
            )

    # copy styles to output
    for f in ctx.files.srcs:
        out = ctx.actions.declare_file(f.basename, sibling = f)
        outs_styles.append(out)

        ctx.actions.run_shell(
            inputs = ctx.files.srcs,
            outputs = [out],
            command = "cp %s %s" % (f.path, out.path),
            use_default_shell_env = True,
        )

    # build typings
    for f in outs_styles:
        out = ctx.actions.declare_file(f.basename.replace(".scss", ".scss.d.ts"), sibling = f)
        outs.append(out)

        ctx.actions.run(
            inputs = [f] + [ctx.executable._tool] + outs_styles + outs_data,
            outputs = [out],
            executable = ctx.executable._tool,
            arguments = [f.short_path, "--implementation", "sass"],
            progress_message = "Generating SCSS type definitions for %s" % f.path,
            use_default_shell_env = False,
            env = { "BAZEL_BINDIR": ctx.bin_dir.path },
        )

    transitive_sources = js_lib_helpers.gather_transitive_sources([], ctx.attr.data)

    transitive_declarations = js_lib_helpers.gather_transitive_declarations(outs, ctx.attr.data)

    outs_depset = depset(outs)

    return struct(
        files = depset(outs + outs_data + outs_styles),
        providers = [
            js_info(
                declarations = outs_depset,
                npm_linked_package_files = depset(),
                npm_linked_packages = depset(),
                npm_package_store_deps = depset(),
                sources = depset(),
                transitive_declarations = transitive_declarations,
                transitive_npm_linked_package_files = depset(),
                transitive_npm_linked_packages = depset(),
                transitive_sources = transitive_sources,
            ),
        ],
    )

scss_typings = rule(
    implementation = _impl,
    attrs = {
        "srcs": attr.label_list(doc = "scss files", allow_files = True),
        "data": attr.label_list(doc = "data files", allow_files = True),
        "_tool": attr.label(
            executable = True,
            cfg = "host",
            allow_files = True,
            default = Label("//:tsm"),
        ),
    },
)
