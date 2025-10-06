load("//common/bazel/rules/typescript:defs.bzl", "ts_library")
load("//common/bazel/rules/tsconfig:defs.bzl", _build_tsconfig = "build_tsconfig")
load("@aspect_bazel_lib//lib:copy_file.bzl", "copy_file")
load("@aspect_rules_js//js:defs.bzl", "js_binary")
load("@aspect_rules_jest//jest:defs.bzl", _jest_test = "jest_test")

def jest_test(name, srcs, deps, data = [], jest_config = None, tsconfig = None, build_tsconfig = None, omit_coverage_deps = False, **kwargs):
    "A macro around the run_jest_test rule"
    if not jest_config:
        copy_file(
            name = "%s_jest_config" % name,
            src = "//:jest.config.js",
            out = "jest.config.js",
            visibility = ["//visibility:public"],
        )
        jest_config = ":%s_jest_config" % name

    coverage_deps = [
        "//:node_modules/c8",
    ]

    types_deps = [
        "//:node_modules/@types/jest",
        "//:node_modules/@types/node",
        "//:node_modules/@types/testing-library__jest-dom",
        "//:jest_types",
    ]

    jest_deps = [
        "//:node_modules/@testing-library/react",
        "//:node_modules/@testing-library/jest-dom",
        "//:node_modules/jsdom-global",
    ]

    jest_setup = [
        "//:jest_setup",
        "//testutils/jest_mocks:jest_mocks",
    ]

    if not omit_coverage_deps:
        jest_setup.extend(coverage_deps)

    for dep in deps:
        if dep in types_deps:
            types_deps.remove(dep)
        if dep in jest_deps:
            jest_deps.remove(dep)
        if dep in jest_setup:
            jest_setup.remove(dep)

    if not tsconfig:
        if build_tsconfig:
            _build_tsconfig(
                name = "%s_tsconfig" % name,
                extends = "//:tsconfig",
                config = build_tsconfig,
                deps = jest_deps + deps + types_deps,
            )
        else:
            _build_tsconfig(
                name = "%s_tsconfig" % name,
                extends = "//:tsconfig",
                config = {
                    "compilerOptions": {
                        "module": "commonjs",
                        "sourceMap": False,
                        "declaration": True,
                        "composite": True,
                    }
                },
                deps = jest_deps + deps + types_deps,
            )
        tsconfig = ":%s_tsconfig" % name

    ts_library(
        name = "%s_lib" % name,
        srcs = srcs,
        tsconfig = tsconfig,
        declaration = True,
        composite = True,
        deps = jest_deps + deps + types_deps,
    )

    _jest_test(
        name = name,
        data = ["%s_lib" % name] + jest_setup + srcs + deps + data,
        config = jest_config,
        node_modules = "//:node_modules",
        tags = [
            "no-bazelci-windows",
            "no-bazelci-mac",
        ],
    )
