"""
Toolchain(s) defined here are very basic, their only purpose for now
is to allow crosscompiling SOME golang programs for aarch32_linux with CGO
enabled. SOME meaning only SQLite was tested. Anything else is not guaranteed.

NB: works only on linux!

NB: the toolchains are host-dependent, they require specific tools installed on
the host system.

On Ubuntu 20.04 the required packages are:
    - build-essential
    - gcc-arm-linux-gnueabihf
    - libc6-dev-armhf-cross
"""

load("@bazel_tools//tools/build_defs/cc:action_names.bzl", "ACTION_NAMES")
load(
    "@bazel_tools//tools/cpp:cc_toolchain_config_lib.bzl",
    "tool_path",
)

# Registers basic aarch toolchains (only aarch32 now).
def register_aarch_toolchains():
    native.register_toolchains(
        "//common/bazel/toolchains/aarch:aarch32_linux_toolchain",
    )

all_link_actions = [
    ACTION_NAMES.cpp_link_executable,
    ACTION_NAMES.cpp_link_dynamic_library,
    ACTION_NAMES.cpp_link_nodeps_dynamic_library,
]

def _impl(ctx):
    # NB: so far we only define the gcc path (sufficient to compile
    # a cgo program with sqlite)
    tool_paths = [
        tool_path(
            name = "gcc",
            path = "/usr/bin/arm-linux-gnueabihf-gcc",
        ),
        tool_path(
            name = "ld",
            path = "/bin/false",
        ),
        tool_path(
            name = "ar",
            path = "/bin/false",
        ),
        tool_path(
            name = "cpp",
            path = "/bin/false",
        ),
        tool_path(
            name = "gcov",
            path = "/bin/false",
        ),
        tool_path(
            name = "nm",
            path = "/bin/false",
        ),
        tool_path(
            name = "objdump",
            path = "/bin/false",
        ),
        tool_path(
            name = "strip",
            path = "/bin/false",
        ),
    ]

    # if we need c++ or other extra stuff do smth like this:
    # features = [
    #     feature(
    #         name = "default_linker_flags",
    #         enabled = True,
    #         flag_sets = [
    #             flag_set(
    #                 actions = all_link_actions,
    #                 flag_groups = ([
    #                     flag_group(
    #                         flags = [
    #                             "-lstdc++",
    #                         ],
    #                     ),
    #                 ]),
    #             ),
    #         ],
    #     ),
    # ]

    return cc_common.create_cc_toolchain_config_info(
        ctx = ctx,
        # use the extra features here
        # features = features,
        cxx_builtin_include_directories = [
            "/usr/arm-linux-gnueabihf/include/",
        ],
        toolchain_identifier = "aarch32_linux_toolchain",
        host_system_name = "local",
        target_system_name = "local",
        target_cpu = "aarch32",
        target_libc = "unknown",
        compiler = "arm-linux-gnueabihf-gcc",
        abi_version = "unknown",
        abi_libc_version = "unknown",
        tool_paths = tool_paths,
    )

cc_toolchain_config = rule(
    implementation = _impl,
    attrs = {},
    provides = [CcToolchainConfigInfo],
)
