load("@aspect_rules_ts//ts:defs.bzl", "ts_config")

def _join(*elements):
    return "/".join([f for f in elements if f])

def _get_workspace_root(tsconfig):
    relative_to = tsconfig.dirname
    workspace_root = "/".join([".."] * len(relative_to.split("/")))
    return workspace_root

def _relative_path(tsconfig, dest):
    relative_to = tsconfig.dirname
    if dest.is_source:
        workspace_root = "/".join([".."] * len(relative_to.split("/")))
        return _join(workspace_root, dest.path)

    from_parts = tsconfig.path.split('/')
    to_parts = dest.path.split('/')

    # get the common parts of the paths
    for i, (from_part, to_part) in enumerate(zip(from_parts, to_parts)):
        if from_part != to_part:
            break
        else:
            i += 1

    # calculate the number of levels to go up from the "from_path"
    levels_up = len(from_parts) - i - 1

    # construct the relative path
    rel_path_parts = [".." for _ in range(levels_up)] + to_parts[i:]
    rel_path = "/".join(rel_path_parts)

    if not rel_path.startswith("."):
        rel_path = "./" + rel_path

    return rel_path

def _get_transition_hash(tsconfig):
    dirname = tsconfig.dirname

    after_fastbuild_str_arr = dirname.split("fastbuild-ST-", 1)
    if len(after_fastbuild_str_arr) == 1:
        return ""

    after_fastbuild_str = after_fastbuild_str_arr[1]
    before_bin_str = after_fastbuild_str.split("/bin")[0]
    return before_bin_str

def _write_tsconfig_rule(ctx):
    content = "\n".join(ctx.attr.content)

    content = content.replace(
        "__extends__",
        _relative_path(ctx.outputs.out, ctx.file.extends),
    )

    content = content.replace(
        "__transitionHash__",
        _get_transition_hash(ctx.outputs.out),
    )

    workspace_root = _get_workspace_root(ctx.outputs.out)
    content = content.replace(
        "__rootDir__",
        workspace_root,
    )

    ctx.actions.write(
        output = ctx.outputs.out,
        content = content,
    )
    return [DefaultInfo(files = depset([ctx.outputs.out]))]

write_tsconfig_rule = rule(
    implementation = _write_tsconfig_rule,
    attrs = {
        "content": attr.string_list(),
        "extends": attr.label(allow_single_file = True),
        "out": attr.output(),
    },
)

def build_tsconfig(name, extends, deps = [], config = None):
    if not config:
        config = dict()

    config["extends"] = "__extends__"

    write_tsconfig_rule(
        name = "%s_tsconfig" % (name),
        extends = Label("%s//%s:%s" % (native.repository_name(), native.package_name(), name)).relative(extends),
        content = [json.encode(config)],
        out = "generated_%s.json" % name,
    )

    ts_config(
        name = name,
        src = "%s_tsconfig" % (name),
        deps = deps + [extends],
    )
