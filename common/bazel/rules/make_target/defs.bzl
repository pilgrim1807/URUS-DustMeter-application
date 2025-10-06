load("@rules_foreign_cc//foreign_cc:providers.bzl", "ForeignCcDepsInfo", "ForeignCcArtifactInfo")

def _impl_make_target(ctx):
    name = ctx.attr.name
    outputs = []
    output_map = {}
    output_groups = {}
    providers = []
    output_copy = None

    if ctx.attr.is_cc:
        output_copy = ctx.actions.declare_directory("%s_copy" % name)

        cc_info = None
        for target in ctx.attr.srcs:
            if CcInfo in target:
                if cc_info:
                    cc_info = cc_common.merge_cc_infos(cc_infos = [
                        cc_info, target[CcInfo]
                    ])
                else:
                    cc_info = target[CcInfo]

        providers.append(cc_info)

        externally_built = ForeignCcArtifactInfo(
            gen_dir = output_copy,
            bin_dir_name = ctx.attr.out_bin_dir,
            lib_dir_name = ctx.attr.out_lib_dir,
            include_dir_name = ctx.attr.out_include_dir,
        )

        providers.append(
            ForeignCcDepsInfo(artifacts = depset(
                [externally_built],
                transitive = _cc_get_transitive_artifacts(ctx.attr.srcs),
            ))
        )

    # copy labels
    files_to_be_mapped = ctx.attr.map_files.keys()
    for target, output_dir in ctx.attr.map_labels.items():
        for file in target.files.to_list():
            path = _get_stipped_file_path(ctx, target, file)
            if path in ctx.attr.exclude_from_labels or path in files_to_be_mapped:
                continue

            if len(output_dir) > 0:
                filename = "%s/%s/%s" % (name, output_dir, path)
            else:
                filename = "%s/%s" % (name, path)

            if hasattr(output_map, path):
                out_file = output_map[path]
            else:
                if file.is_directory:
                    out_file = ctx.actions.declare_directory(filename)
                else:
                    out_file = ctx.actions.declare_file(filename)

                output_map[path] = out_file
                outputs.append(out_file)

            ctx.actions.run_shell(
                outputs = [out_file],
                inputs = [file],
                command = "cp -LR $1 $2",
                arguments = [file.path, out_file.path]
            )

    # copy files
    for target, source in ctx.attr.map_files.items():
        source = _get_source_location(ctx, source)

        if hasattr(output_map, source):
            out_file = output_map[source]
        else:
            out_file = ctx.actions.declare_file("%s/%s" % (name, target))
            output_map[source] = out_file
            outputs.append(out_file)

        ctx.actions.run_shell(
            outputs = [out_file],
            inputs = ctx.files.srcs,
            command = "cp -LR $1 $2",
            arguments = [source, out_file.path]
        )

    if ctx.attr.is_cc:
        # save generated files as copy
        ctx.actions.run_shell(
            outputs = [output_copy],
            inputs = outputs,
            command = " && ".join([
                """cp -LR "{source}" "{target}" """,
                """find "{target}" -type f -exec touch -r "{source}" "{{}}" \\;"""
            ]).format(
                source = "%s/%s" % (output_copy.dirname, name),
                target = "%s/%s" % (output_copy.dirname, output_copy.basename),
            ),
            arguments = []
        )

        outputs.append(output_copy)
        output_groups["gen_dir"] = depset([output_copy])

    # create output groups
    for group_name, files in ctx.attr.output_groups.items():
        group_files = []
        for filepath in files:
            if filepath in output_map.keys():
                group_files.append(output_map[filepath])

        output_groups[group_name] = group_files

    runfiles = ctx.runfiles(
        files = outputs,
        collect_data = True,
        collect_default = True,
        transitive_files = depset(transitive = [
            depset(ctx.files.srcs),
        ])
    )

    return [
        DefaultInfo(
            files = depset(direct = outputs),
            runfiles = runfiles,
        ),
        OutputGroupInfo(**output_groups),
    ] + providers

def _get_source_location(ctx, source):
    source = ctx.expand_location(source, ctx.attr.srcs)

    if source.startswith("bazel-out"):
        return source

    if source.startswith("/"):
        return ctx.bin_dir.path + "/" + source[1:]

    if source.startswith("./"):
        source = source[2:]

    return source

def _get_stipped_file_path(ctx, target, file):
    strip_prefix_map = ctx.attr.label_strip_prefix
    path = file.short_path

    if not target in strip_prefix_map:
        return path

    strip_prefix = strip_prefix_map[target]

    if path.startswith(strip_prefix):
        return path[len(strip_prefix):]
    return path

def _cc_get_transitive_artifacts(deps):
    artifacts = []
    for dep in deps:
        foreign_dep = _cc_get_foreign_cc_dep(dep)
        if foreign_dep:
            artifacts.append(foreign_dep.artifacts)
    return artifacts

def _cc_get_foreign_cc_dep(dep):
    return dep[ForeignCcDepsInfo] if ForeignCcDepsInfo in dep else None

make_target = rule(
    implementation = _impl_make_target,
    attrs = {
        "srcs": attr.label_list(mandatory = True),
        "map_labels": attr.label_keyed_string_dict(allow_empty = True, default = {}),
        "exclude_from_labels": attr.string_list(allow_empty = True, default = []),
        "label_strip_prefix": attr.label_keyed_string_dict(allow_empty = True, default = {}),
        "map_files": attr.string_dict(allow_empty = True, default = {}),
        "output_groups": attr.string_list_dict(allow_empty = True, default = {}),
        "is_cc": attr.bool(default = False),
        "out_bin_dir": attr.string(mandatory = False, default = "bin"),
        "out_lib_dir": attr.string(mandatory = False, default = "lib"),
        "out_include_dir": attr.string(mandatory = False, default = "include"),
    },
)
