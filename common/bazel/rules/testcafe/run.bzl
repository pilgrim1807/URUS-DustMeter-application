load("//common/bazel/rules/runfiles:defs.bzl", "runfiles")
load("@aspect_rules_js//js:providers.bzl", "JsInfo", "js_info")

def _testcafe_run_test_impl(ctx):
    # Append data files to transitive dependencies
    files_depsets = []
    for d in (ctx.attr.data + ctx.attr.srcs):
        if JsInfo in d:
            files_depsets.append(d[JsInfo].sources)
            files_depsets.append(d[JsInfo].transitive_sources)
            files_depsets.append(d[JsInfo].npm_linked_package_files)
            files_depsets.append(d[JsInfo].transitive_npm_linked_package_files)
        # if OutputGroupInfo in d:
        #     files_depsets.append(d.)
    files = depset(transitive = files_depsets)

    # Also include files from npm fine grained deps as inputs
    node_modules_depsets = []
    for dep in ctx.attr.data:
        if JsInfo in dep:
            node_modules_depsets.append(d[JsInfo].sources)
            node_modules_depsets.append(d[JsInfo].transitive_sources)
            node_modules_depsets.append(d[JsInfo].npm_linked_package_files)
            node_modules_depsets.append(d[JsInfo].transitive_npm_linked_package_files)
    node_modules = depset(transitive = node_modules_depsets)

    test_files = []
    for d in ctx.attr.srcs:
        if JsInfo in d:
            test_files += d[JsInfo].sources.to_list()
        if DefaultInfo in d:
            test_files += d[DefaultInfo].files.to_list()

    executable = """#!/usr/bin/env bash
# --- begin runfiles.bash initialization v2 ---
# Copy-pasted from the Bazel Bash runfiles library v2.
# https://github.com/bazelbuild/rules_nodejs/blob/f6ffed591aad320778bd9d6f35cb860dbde8e7af/internal/node/launcher.sh
set -uo pipefail; f=bazel_tools/tools/bash/runfiles/runfiles.bash
source "${{RUNFILES_DIR:-/dev/null}}/$f" 2>/dev/null || \
  source "$(grep -sm1 "^$f " "${{RUNFILES_MANIFEST_FILE:-/dev/null}}" | cut -f2- -d' ')" 2>/dev/null || \
  source "$0.runfiles/$f" 2>/dev/null || \
  source "$(grep -sm1 "^$f " "$0.runfiles_manifest" | cut -f2- -d' ')" 2>/dev/null || \
  source "$(grep -sm1 "^$f " "$0.exe.runfiles_manifest" | cut -f2- -d' ')" 2>/dev/null || \
  {{ echo>&2 "ERROR: cannot find $f"; exit 1; }}; f=; set -e
# --- end runfiles.bash initialization v2 ---
readonly TESTCAFE=$(rlocation "{TMPL_testcafe}")
readonly ARGS="{TMPL_args}"
printf "\nRunning jest tests\n-----------------------------------------------------------------------------\n"
echo "pwd:" ${{PWD}}
printf "\n"
readonly COMMAND="${{TESTCAFE}} ${{ARGS}} $@"
${{COMMAND}}
""".format(
        TMPL_testcafe = _runfiles_path(ctx, ctx.executable._testcafe_runner),
        TMPL_args = " ".join([
            "--tests=%s" % " ".join([_runfiles_path(ctx, f) for f in test_files]),
            "--root=%s" % ctx.attr.root,
            "--screenshots=%s" % ctx.attr.screenshots,
        ] + [
            "--browser=%s" % b for b in ctx.attr.browsers
        ])
    )

    ctx.actions.write(
        output = ctx.outputs.executable,
        is_executable = True,
        content = executable,
    )

    transitive = ctx.runfiles(
        transitive_files = depset(transitive = [files, node_modules]),
    )

    default_runfiles = runfiles.collect(
        ctx = ctx,
        files = ctx.files._testcafe_runner + ctx.files.data,
        targets = [
            ctx.attr._testcafe_runner,
        ],
    )
    default_runfiles = default_runfiles.merge(transitive)

    return [
        DefaultInfo(
            executable = ctx.outputs.executable,
            runfiles = default_runfiles,
        ),
    ]

testcafe_run_test = rule(
    attrs = {
        "srcs": attr.label_list(
            allow_files = True,
            mandatory = True,
            doc = "test sources",
        ),
        "data": attr.label_list(
            allow_files = True,
            mandatory = False,
            default = [],
            doc = "data files",
        ),
        "root": attr.string(
            mandatory = True,
            doc = "bundle root directory",
        ),
        "screenshots": attr.string(
            mandatory = False,
            doc = "screenshots directory",
        ),
        "browsers": attr.string_list(
            mandatory = True,
            doc = "browsers list",
        ),
        "_testcafe_runner": attr.label(
            default = Label("//common/bazel/rules/testcafe:runner_binary"),
            cfg = "target",
            executable = True,
        ),
    },
    test = True,
    implementation = _testcafe_run_test_impl,
)

def _runfiles_path(ctx, file):
    if file.short_path.startswith("../"):
        return file.short_path[3:]
    else:
        return ctx.workspace_name + "/" + file.short_path

def _join(*elements):
    return "/".join([f for f in elements if f])
