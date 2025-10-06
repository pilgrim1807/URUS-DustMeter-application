load("//common/bazel/rules/docker:run.bzl", "container_run_test")
load("@bazel_tools//tools/build_defs/pkg:pkg.bzl", "pkg_tar")

def phpunit_test(name, src = [], tars = [], bootstrap = ""):
    runner = [
        "php",
        "/phpunit.phar",
    ]

    if bootstrap != "":
        runner.append("--bootstrap")
        runner.append("/tests/%s" % bootstrap)

        src.append(bootstrap)

    runner.append("tests")

    pkg_tar(
        name = "%s_src" % name,
        srcs = src,
        mode = "0644",
        package_dir = "/tests",
    )

    container_run_test(
        name = "phpunit_%s" % name,
        timeout = "short",
        directory = "/",
        docker_run_flags = [
            "-t",
        ],
        image = "//infra/containers/applications/phpunit:phpunit.tar",
        runner = " ".join(runner),
        tars = [
            ":%s_src" % name,
        ] + tars,
    )
