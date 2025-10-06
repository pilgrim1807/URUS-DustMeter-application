load("//common/bazel/rules/runfiles:defs.bzl", "runfiles", "get_runfiles_bash")

def _binenv_impl(ctx):
    script = _mk_executable_sh(ctx)

    ctx.actions.write(
        output = ctx.outputs.executable,
        content = script,
        is_executable = True,
    )

    data_runfiles = _mk_runfiles(ctx)
    return [DefaultInfo(runfiles = data_runfiles)]

binenv = rule(
    _binenv_impl,
    attrs = {
        "bin": attr.label(
            executable = True,
            mandatory = True,
            cfg = "target",
        ),
        "env": attr.string_dict(
            mandatory = True,
            allow_empty = False,
        ),
        "data": attr.label_list(
            mandatory = False,
            allow_files = True,
        ),
        "_bazel_tools": attr.label(
            default = Label("@bazel_tools//tools/bash/runfiles"),
            allow_single_file = True,
        ),
    },
    executable = True,
)

def _build_with_env_impl(ctx):
    env = _process_env_vars(ctx)

    tools = [ctx.info_file, ctx.version_file]
    tools.extend(ctx.files.bin)
    tools.extend(ctx.files.data)

    if ctx.attr.bin[DefaultInfo].default_runfiles:
        tools.append(ctx.attr.bin[DefaultInfo].default_runfiles.files)

    for data in ctx.attr.data:
        tools.append(data[DefaultInfo].default_runfiles.files)

    ctx.actions.run(
        inputs = [],
        outputs = ctx.outputs.outs,
        executable = ctx.executable.bin,
        tools = tools,
        env = env,
    )

    return [DefaultInfo(files = depset(ctx.outputs.outs))]

build_with_env = rule(
    _build_with_env_impl,
    attrs = {
        "bin": attr.label(
            executable = True,
            mandatory = True,
            cfg = "target",
        ),
        "env": attr.string_dict(
            mandatory = True,
            allow_empty = False,
        ),
        "data": attr.label_list(
            mandatory = False,
            allow_files = True,
        ),
        "outs": attr.output_list(
            allow_empty = False,
        ),
        "_bazel_tools": attr.label(
            default = Label("@bazel_tools//tools/bash/runfiles"),
            allow_single_file = True,
        ),
    },
)

def _mk_executable_sh(ctx):
    env_variables = _process_env_vars(ctx)
    envs = ""

    for k in env_variables:
        envs += "%s='%s' " % (k, env_variables[k])

    script = "#!/bin/bash\n%s\n%s %s $@" % (get_runfiles_bash(), envs, ctx.executable.bin.short_path)
    return script

def _mk_runfiles(ctx):
    data_runfiles = ctx.runfiles(collect_data = True, files = [ctx.executable.bin, ctx.info_file, ctx.version_file])
    data_runfiles = data_runfiles.merge(ctx.attr.bin.data_runfiles)
    data_runfiles = data_runfiles.merge(ctx.attr._bazel_tools[DefaultInfo].default_runfiles)
    data_runfiles = data_runfiles.merge(runfiles.collect(ctx = ctx))

    return data_runfiles

def _process_env_vars(ctx):
    envs = {
        "STAMP_FILES": ",".join([ctx.version_file.short_path, ctx.info_file.short_path]),
    }

    for k in ctx.attr.env:
        envs[k] = ctx.expand_location(ctx.attr.env[k], ctx.attr.data)

    return envs
