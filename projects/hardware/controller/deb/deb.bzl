load("@rules_pkg//:pkg.bzl", "pkg_deb", "pkg_tar")

def _version_file_impl(ctx):
    outfile = ctx.actions.declare_file(ctx.attr.name + ".version")

    ctx.actions.run_shell(
        inputs = [ctx.version_file] + ctx.files.srcs,
        outputs = [outfile],
        command ="""
            set -euo pipefail
            VER=$(grep ^COMMIT_COUNTER "%s" || echo "dev");
            echo "$VER" | cut -d' ' -f2 > "%s"
        """ % (ctx.version_file.path, outfile.path)
    )

    return [DefaultInfo(
        files = depset([outfile])
    )]

_version_file = rule(
    attrs = {
        # this attribute does not used to actualy generate the version file
        # but it is rather used to trick basel to regenerate
        # the file if any dependency has been changed.
        "srcs": attr.label_list(mandatory=True)
    },
    implementation = _version_file_impl
)

def dpkg(
    name,
    srcs,
    package,
    arch,
    description,
    maintainer,
    visibility = ["//visibility:public"],
):
    _version_file(name="package_version_%s" % name, srcs=srcs)

    pkg_tar(
        name = "package_tar_%s" % name,
        srcs = srcs,
    )

    pkg_deb(
        name = name,
        architecture = arch,
        data = ":package_tar_%s" % name,
        description = description,
        maintainer = maintainer,
        package = package,
        version_file = ":package_version_%s" % name,
        visibility = visibility,
    )
