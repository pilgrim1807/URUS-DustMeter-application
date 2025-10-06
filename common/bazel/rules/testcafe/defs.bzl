load("@io_bazel_rules_docker//docker/util:run.bzl", "container_run_and_extract")
load("@io_bazel_rules_docker//container:container.bzl", "container_image")
load("@io_bazel_rules_docker//nodejs:image.bzl", "nodejs_image")
load("//common/bazel/rules/docker:run.bzl", "container_run_test")
load(":well_known.bzl", "well_known_browsers", "browsers_platform_map", "known_standalone_browsers")
load(":run.bzl", "testcafe_run_test")

def testcafe_test(
    name,
    srcs,
    data = [],
    browsers = [],
    root = None,
    screenshots = None,
    **kwargs
):
    """A macro around the testcafe runner"""
    test_data = [
        "//common/bazel/rules/testcafe/bin/mac",
        "//common/bazel/rules/testcafe:runner_lib",
    ] + data

    local_browsers = select({ "//conditions:default": [] })
    docker_browsers = []
    for browser in browsers:
        if browsers_platform_map[browser]:
            local_browsers += browsers_platform_map[browser]
            docker_browsers.append(well_known_browsers[browser]["linux"])

    # FIXME: remove manual after fixing docker test runner
    testcafe_run_test(
        name = name,
        srcs = srcs,
        data = test_data + known_standalone_browsers,
        root = root,
        screenshots = screenshots,
        browsers = local_browsers,
        tags = ["no-sandbox", "manual"],
    )

    native.filegroup(
        name = "%s_sources" % name,
        srcs = srcs,
    )

    runner_args = [
        "--tests=$(locations :%s_sources)" % name,
        "--root=%s" % root,
        "--screenshots=%s" % screenshots,
    ] + [
        "--browser=%s" % b for b in docker_browsers
    ]

    nodejs_image(
        name = "%s_nodejs_image_arm64" % name,
        entry_point = "//common/bazel/rules/testcafe:runner",
        templated_args = runner_args,
        data = test_data + srcs + [
            "%s_sources" % name,
            "//:tsconfig.json",
        ],
        base = "//common/bazel/rules/testcafe/container:docker_image_arm64",
        node_repository_name = "nodejs_linux_arm64",
        include_node_repo_args = False,
        layers = [
            "@nodejs_linux_arm64//:node_bin",
        ],
    )

    nodejs_image(
        name = "%s_nodejs_image_amd64" % name,
        entry_point = "//common/bazel/rules/testcafe:runner",
        templated_args = runner_args,
        data = test_data + srcs + [
            "%s_sources" % name,
            "//:tsconfig.json",
        ],
        base = "//common/bazel/rules/testcafe/container:docker_image_amd64",
        node_repository_name = "nodejs_linux_amd64",
        include_node_repo_args = False,
        layers = [
            "@nodejs_linux_amd64//:node_bin",
        ],
    )

    container_image(
        name = "%s_container_image_amd64" % name,
        architecture = "amd64",
        base = ":%s_nodejs_image_amd64" % name,
    )

    container_image(
        name = "%s_container_image_arm64" % name,
        architecture = "arm64",
        base = ":%s_nodejs_image_arm64" % name,
    )

    container_run_test(
        name = "%s_amd64" % name,
        runner = "",
        image = ":%s_container_image_amd64.tar" % name,
        target_compatible_with = [
            "@platforms//cpu:x86_64",
        ],
        tags = ["manual"],
    )

    container_run_test(
        name = "%s_arm64" % name,
        runner = "",
        image = ":%s_container_image_arm64.tar" % name,
        target_compatible_with = [
            "@platforms//cpu:arm64",
        ],
        tags = ["manual"],
    )

    container_run_and_extract(
        name = "%s_container_screenshots_amd64" % name,
        docker_run_flags = [
            "-e='EXTRA_OPTIONS=--take-screenshots --export-screenshots=/tmp/screenshots'",
        ],
        commands = [""],
        extract_file = "/tmp/screenshots",
        image = ":%s_container_image_amd64.tar" % name,
        tags = ["manual"],
    )

    container_run_and_extract(
        name = "%s_container_screenshots_arm64" % name,
        docker_run_flags = [
            "-e='EXTRA_OPTIONS=--take-screenshots --export-screenshots=/tmp/screenshots'",
        ],
        commands = [""],
        extract_file = "/tmp/screenshots",
        image = ":%s_container_image_arm64.tar" % name,
        tags = ["manual"],
    )
