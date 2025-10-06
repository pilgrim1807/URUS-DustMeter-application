load("@io_bazel_rules_go//go:def.bzl", "go_library")

GEN_PREFIX = "bindata_"

def _rule_bindata_impl(ctx):
    outfile = ctx.new_file("bindata.go")

    dirs = []
    for f in ctx.files.srcs:
        dirs += [f.dirname]

    args = [
        "-o=" + outfile.path,
        "-prefix=" + ctx.attr.strip_prefix,
        "-pkg=" + ctx.attr.lib_name,
    ] + dirs

    ctx.actions.run(
      outputs = [outfile],
      inputs = ctx.files.srcs,
      mnemonic = "GenBindata",
      executable = ctx.executable._generator,
      arguments = args,
    )


    return [
      DefaultInfo(
          files = depset([outfile]),
      )
    ]

_rule_bindata = rule(
    _rule_bindata_impl,
    attrs = {
        "srcs": attr.label_list(allow_files = True),
        "lib_name": attr.string(),
        "strip_prefix": attr.string(),
        "_generator": attr.label(
            default = Label("@com_github_jteeuwen_go_bindata//go-bindata:go-bindata"),
            allow_single_file = True,
            executable = True,
            cfg = "host",
        ),
    },
)

def go_bindata(name,srcs, importpath, strip_prefix):
    _rule_bindata(
        name = GEN_PREFIX + name,
        lib_name = name,
        srcs = srcs,
        strip_prefix = strip_prefix,
    )

    go_library(
        name = name,
        srcs = [":" + GEN_PREFIX + name],
        importpath = importpath,
        deps = [],
        visibility = ["//visibility:public"],
    )
