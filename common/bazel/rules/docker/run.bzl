_tar_filetype = [".tar"]

def _run_test_impl(ctx):
    name = ctx.attr.name
    script = ctx.actions.declare_file(name + ".build")
    toolchain_info = ctx.toolchains["@io_bazel_rules_docker//toolchains/docker:toolchain_type"].info
    docker_run_flags = ctx.attr.docker_run_flags
    runner = ctx.attr.runner
    image = ctx.file.image
    image_id_extractor = ctx.attr._extract_image_id[DefaultInfo].files_to_run.executable

    extra_files = _files_short_path(ctx.files.files)
    tar_files = _files_short_path(ctx.files.tars)

    docker_env = _process_env(ctx)
    env_file = ctx.actions.declare_file(name + ".env")
    ctx.actions.write(env_file, "\n".join(docker_env))

    ctx.actions.expand_template(
        template = ctx.file._run_tpl,
        output = script,
        substitutions = {
            "%{command}": runner,
            "%{docker_flags}": " ".join(toolchain_info.docker_flags),
            "%{docker_run_flags}": " ".join(docker_run_flags),
            "%{docker_tool_path}": toolchain_info.tool_path,
            "%{image_id_extractor_path}": image_id_extractor.short_path,
            "%{image_tar}": image.short_path,
            "%{extra_files}": extra_files,
            "%{extra_files_dir}": ctx.attr.directory,
            "%{tar_files}": tar_files,
            "%{env_file_path}": env_file.short_path,
            "%{stamp_env_file}": "",
            "%{extract_file}": "",
            "%{extract_file_inputs}": "",
            "%{extract_outputs}": "",
        },
        is_executable = True,
    )

    return [DefaultInfo(
        runfiles = ctx.runfiles(files = [image_id_extractor, image, env_file] + ctx.files.files + ctx.files.tars),
        executable = script,
    )]

container_run_test = rule(
    attrs = {
        "runner": attr.string(
            mandatory = True,
            doc = """Test runner.

            Command to start inside container to run tests""",
        ),
        "directory": attr.string(
            mandatory = False,
            default = "/",
            doc = """Target directory.

            The directory in which to expand the specified files, defaulting to '/'.
            Only makes sense accompanying files""",
        ),
        "files": attr.label_list(
            allow_files = True,
            cfg = "target",
            doc = """File to copy in the container.

            A list of files that should be copied in the Docker container.""",
        ),
        "tars": attr.label_list(
            allow_files = _tar_filetype,
            cfg = "target",
            doc = """Tar file to extract in the container.

            A list of tar files whose content should be extracted in the Docker container.""",
        ),
        "image": attr.label(
            executable = True,
            doc = "The image to run the tests in.",
            mandatory = True,
            allow_single_file = True,
            cfg = "target",
        ),
        "docker_run_flags": attr.string_list(
            doc = "Extra flags to pass to the docker run command.",
            mandatory = False,
        ),
        "env": attr.string_dict(),
        "_run_tpl": attr.label(
            default = Label("//common/bazel/rules/docker:run.sh.tpl"),
            allow_single_file = True,
        ),
        "_extract_image_id": attr.label(
            default = Label("//common/bazel/rules/docker/cmd/extract_image_id"),
            cfg = "target",
            executable = True,
        ),
    },
    executable = True,
    test = True,
    implementation = _run_test_impl,
    toolchains = ["@io_bazel_rules_docker//toolchains/docker:toolchain_type"],
)

def _build_impl(ctx):
    if ctx.attr.extract_file == "" and len(ctx.attr.extract_files) == 0:
        fail("at least one of extract_file or extract_files must be set")

    name = ctx.attr.name
    script = ctx.actions.declare_file(name + ".build")
    toolchain_info = ctx.toolchains["@io_bazel_rules_docker//toolchains/docker:toolchain_type"].info
    docker_run_flags = ctx.attr.docker_run_flags
    commands = ctx.attr.commands
    image = ctx.file.image
    image_id_extractor = ctx.attr._extract_image_id[DefaultInfo].files_to_run.executable

    extra_files = _files_path(ctx.files.files)
    tar_files = _files_path(ctx.files.tars)

    docker_env = _process_env(ctx)
    env_file = ctx.actions.declare_file(name + ".env")
    ctx.actions.write(env_file, "\n".join(docker_env) + "\n")
    stamp_env_file = ctx.actions.declare_file(name + "_stamp.env")

    extract_inputs = ctx.attr.extract_files
    outputs = [ctx.actions.declare_file(name + f) for f in extract_inputs]
    extract_outputs = [f.path for f in outputs]

    output = ctx.actions.declare_file(name + ctx.attr.extract_file)

    ctx.actions.expand_template(
        template = ctx.file._run_tpl,
        output = script,
        substitutions = {
            "%{command}": _process_commands(commands),
            "%{docker_flags}": " ".join(toolchain_info.docker_flags),
            "%{docker_run_flags}": " ".join(docker_run_flags),
            "%{docker_tool_path}": toolchain_info.tool_path,
            "%{image_id_extractor_path}": image_id_extractor.path,
            "%{image_tar}": image.path,
            "%{extra_files}": extra_files,
            "%{extra_files_dir}": ctx.attr.directory,
            "%{extract_file}": ctx.attr.extract_file,
            "%{extract_file_inputs}": " ".join(extract_inputs),
            "%{extract_outputs}": " ".join(extract_outputs),
            "%{output}": output.path,
            "%{tar_files}": tar_files,
            "%{env_file_path}": env_file.path,
            "%{stamp_env_file}": stamp_env_file.path,
            "%{static_status}": ctx.version_file.path,
            "%{volatile_status}": ctx.info_file.path,
        },
        is_executable = True,
    )


    ctx.actions.run(
        inputs = ctx.files.files + ctx.files.tars + [ctx.version_file, ctx.info_file],
        outputs = depset([output, stamp_env_file] + outputs).to_list(),
        tools = [image_id_extractor, image, env_file],
        executable = script,
        use_default_shell_env = True,
    )

    return [DefaultInfo(
        files = depset([output] + outputs),
    )]

container_run_build = rule(
    attrs = {
        "commands": attr.string_list(
            doc = "A list of commands to run in the container.",
            mandatory = True,
            allow_empty = False,
        ),
        "directory": attr.string(
            mandatory = False,
            default = "/",
        ),
        "files": attr.label_list(
            allow_files = True,
            cfg = "target",
            doc = """File to copy in the container.

            A list of files that should be copied in the Docker container.""",
        ),
        "tars": attr.label_list(
            allow_files = _tar_filetype,
            mandatory = False,
            cfg = "target",
            doc = """Tar file to extract in the container.

            A list of tar files whose content should be extracted in the Docker container.""",
        ),
        "image": attr.label(
            executable = True,
            doc = "The image to run the build in.",
            mandatory = True,
            allow_single_file = True,
            cfg = "target",
        ),
        "extract_file": attr.string(),
        "extract_files": attr.string_list(),
        "docker_run_flags": attr.string_list(
            doc = "Extra flags to pass to the docker run command.",
            mandatory = False,
        ),
        "env": attr.string_dict(),
        "_run_tpl": attr.label(
            default = Label("//common/bazel/rules/docker:run.sh.tpl"),
            allow_single_file = True,
        ),
        "_extract_image_id": attr.label(
            default = Label("//common/bazel/rules/docker/cmd/extract_image_id"),
            cfg = "target",
            executable = True,
        ),
    },
    doc = ("This rule runs a set of commands in a given image, waits" +
           "for the commands to finish, and then extracts a given file" +
           " from the container to the bazel-out directory."),
    implementation = _build_impl,
    toolchains = ["@io_bazel_rules_docker//toolchains/docker:toolchain_type"],
)

def _process_commands(command_list):
    # Use the $ to allow escape characters in string
    return 'sh -c $\"{0}\"'.format(" && ".join(command_list))

def _files_short_path(file_list):
    files = " ".join(["\"" + f.short_path + "\"" for f in file_list])
    if len(files) == 0:
        files = "\"\""
    return files

def _files_path(file_list):
    files = " ".join(["\"" + f.path + "\"" for f in file_list])
    if len(files) == 0:
        files = "\"\""
    return files

def _process_env(ctx):
    return [
        "{}={}".format(
            ctx.expand_make_variables("env", key, {}),
            ctx.expand_make_variables("env", value, {}),
        )
        for key, value in ctx.attr.env.items()
    ]
