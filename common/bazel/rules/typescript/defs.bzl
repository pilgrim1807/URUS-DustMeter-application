load("@aspect_rules_js//js:defs.bzl", "js_library")
load("@bazel_skylib//lib:partial.bzl", "partial")
load("@bazel_skylib//rules:copy_file.bzl", "copy_file")
load("@aspect_rules_ts//ts:defs.bzl", _ts_project = "ts_project")
load("//common/bazel/rules/tsconfig:defs.bzl", _build_tsconfig = "build_tsconfig")

def ts_project(name, srcs, deps = [], validate = False, build_tsconfig = None, tsconfig = None, **kwargs):
    if build_tsconfig != None:
        _build_tsconfig(
            name = "%s_tsconfig" % (name),
            extends = "//:tsconfig",
            config = build_tsconfig,
        )

    _ts_project(
        name = name,
        srcs = srcs,
        deps = deps,
        tsconfig = not tsconfig and build_tsconfig != None and "%s_tsconfig" % (name) or tsconfig,
        tsc = "//:tsc",
        validate = validate,
        **kwargs
    )

def ts_library(name, srcs, deps = [], visibility = None, **kwargs):
    ts_project(
        name = "%s_project" % (name),
        srcs = srcs,
        deps = deps,
        **kwargs
    )

    native.filegroup(
        name = "%s_types" % (name),
        srcs = [":%s_project" % (name)],
        output_group = "types",
    )

    js_library(
        name = name,
        srcs = [":%s_project" % (name), "%s_types" % (name)],
        deps = deps,
        visibility = visibility,
    )
