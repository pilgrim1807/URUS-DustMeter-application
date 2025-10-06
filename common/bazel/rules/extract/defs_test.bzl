load("@bazel_skylib//lib:unittest.bzl", "asserts", "analysistest")
load(":defs.bzl", "extract")

# positive case: extract everything
def _extracted_directory_test_impl(ctx):
    env = analysistest.begin(ctx)

    target_under_test = analysistest.target_under_test(env)
    actions = analysistest.target_actions(env)
    asserts.equals(env, 1, len(actions))
    action_output = actions[0].outputs.to_list()[0]

    asserts.equals(env, target_under_test.label.name, action_output.basename)

    return analysistest.end(env)

extracted_directory_test = analysistest.make(_extracted_directory_test_impl)

# positive case: set outputs
def _extracted_directory_with_outputs_test_impl(ctx):
    env = analysistest.begin(ctx)

    target_under_test = analysistest.target_under_test(env)
    actions = analysistest.target_actions(env)
    asserts.equals(env, 1, len(actions))
    action_outputs = actions[0].outputs.to_list()

    asserts.equals(env, "foo.txt", action_outputs[0].basename)
    asserts.equals(env, "ping", action_outputs[1].basename)

    return analysistest.end(env)

extracted_directory_with_outputs_test = analysistest.make(_extracted_directory_with_outputs_test_impl)

# runner
def _test_extract(name, src, target_compatible_with, test_case, **kwargs):
    extract(
        name = "extracted_files_subject_%s" % name,
        src = src,
        tags = ["manual"],
        target_compatible_with = target_compatible_with,
        **kwargs,
    )
    native.filegroup(
        name = "artefacts_%s" % name,
        srcs = [":extracted_files_subject_%s" % name],
    )

    if test_case == "extracted_directory_test":
        extracted_directory_test(
            name = "extracted_directory_test_%s" % name,
            target_under_test = ":extracted_files_subject_%s" % name,
            target_compatible_with = target_compatible_with,
        )

    if test_case == "extracted_directory_with_outputs_test":
        extracted_directory_with_outputs_test(
            name = "extracted_directory_test_%s" % name,
            target_under_test = ":extracted_files_subject_%s" % name,
            target_compatible_with = target_compatible_with,
        )

    native.sh_test(
        name = "artefacts_test_%s" % name,
        srcs = [":extract_test.sh"],
        args = ["common/bazel/rules/extract/extracted_files_subject_%s common/bazel/rules/extract/testdata/out" % name],
        data = [":artefacts_%s" % name, "//common/bazel/rules/extract/testdata:out"],
        target_compatible_with = target_compatible_with,
    )

def extract_test_suite(name, src, test_case, target_compatible_with = None, **kwargs):
    _test_extract(name, src, target_compatible_with, test_case, **kwargs)

    native.test_suite(
        name = name,
        tests = [
            ":extracted_directory_test_%s" % name,
            ":artefacts_test_%s" % name,
        ],
    )
