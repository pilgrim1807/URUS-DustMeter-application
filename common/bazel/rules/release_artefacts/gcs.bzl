def _impl(ctx):
    if ctx.attr.destination[-1] == "/":
        fail('Destination name must not end with "/"')

    input = ctx.file.src

    uploader_file = ctx.attr.uploader_target[DefaultInfo].files_to_run.executable

    cmd = "#!/bin/bash\n\n"
    cmd += "set -euo pipefail\n\n"
    cmd += uploader_file.short_path

    if ctx.attr.log_level:
        cmd += " -log-level=%s" % ctx.attr.log_level

    if ctx.attr.recheck:
        cmd += " -recheck"

    if ctx.attr.create_sha256_file:
        cmd += " -create-sha256-file"

    if ctx.attr.public:
        cmd += " -public"

    cmd += " -stamp-files=%s" % ",".join([ctx.version_file.short_path, ctx.info_file.short_path])

    cmd += " %s" % input.short_path
    cmd += " " + ctx.attr.destination

    ctx.actions.write(
        output = ctx.outputs.executable,
        content = cmd,
    )

    runfiles = ctx.runfiles(files = [input, uploader_file, ctx.info_file, ctx.version_file])

    return [DefaultInfo(runfiles = runfiles)]

_gcs_upload = rule(
    attrs = {
        "src": attr.label(
            allow_single_file = True,
            mandatory = True,
            doc = "source file (label), e.g. :main_deploy.jar",
        ),
        "destination": attr.string(
            mandatory = True,
            doc = "Target GCS filepath (string), e.g. gs://bucketName/someFolderStructure/main_deploy.jar",
        ),
        "recheck": attr.bool(
            default = False,
            doc = "Whether file should be rechecked after uploading (use carefully because it could increase execution time and request costs)",
        ),
        "create_sha256_file": attr.bool(
            default = False,
            doc = "Whether uploader should create file with sha256 extension containing the original file SHA256 checksum",
        ),
        "public": attr.bool(
            default = False,
            doc = "Make file public i.e. readable by allUsers",
        ),
        "log_level": attr.string(
            mandatory = False,
            default = "warn",
        ),
        "uploader_target": attr.label(
            default = Label("//projects/cicd/cmd/tools/artefact-uploader"),
            cfg = "target",
            executable = True,
        ),
    },
    executable = True,
    implementation = _impl,
    doc = "Upload file to GCS bucket.",
)

def gcs_upload(
        name,
        src,
        destination,
        recheck = False,
        create_sha256_file = False,
        public = False,
        log_level = "warn",
        uploader_target = "//projects/cicd/cmd/tools/artefact-uploader"):
    _gcs_upload(
        name = name,
        src = src,
        destination = destination,
        recheck = recheck,
        create_sha256_file = create_sha256_file,
        public = public,
        log_level = log_level,
        uploader_target = uploader_target,
    )
