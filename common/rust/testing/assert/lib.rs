pub mod file_equal;
pub use crate::file_equal::check_file_equality;
pub use serde_json;
pub use serde_yaml;

#[macro_export]
macro_rules! assert_eq_file {
    ($actual: expr, $expected: expr) => {{
        match $crate::file_equal::check_file_equality($actual, $expected) {
            Ok(_) => { /* do nothing */ }
            Err(test_result) => panic!("file mismatch\n{:#?}", test_result),
        }
    }};
}

#[macro_export]
macro_rules! assert_eq_yaml_value {
    ($actual:expr, $expected:expr) => {{
        assert_json_eq!($actual, $expected);
    }};
}

#[macro_export]
macro_rules! assert_eq_str_yaml {
    ($actual:expr, $expected:expr) => {{
        let actual_value: $crate::serde_yaml::Value =
            $crate::serde_yaml::from_str($actual).expect("serializing actual str");
        let expected_value: $crate::serde_yaml::Value =
            $crate::serde_yaml::from_str($expected).expect("serializing expected str");
        assert_json_eq!(actual_value, expected_value);
    }};
}

#[macro_export]
macro_rules! assert_eq_file_yaml {
    ($actual:expr, $expected:expr) => {{
        let actual_str = std::fs::read_to_string($actual).expect("reading actual file");
        let expected_str = std::fs::read_to_string($expected).expect("reading expected file");
        let actual_value: $crate::serde_json::Value =
            $crate::serde_yaml::from_str(&actual_str).expect("serializing actual str");
        let expected_value: $crate::serde_json::Value =
            $crate::serde_yaml::from_str(&expected_str).expect("serializing expected str");
        assert_json_eq!(actual_value, expected_value);
    }};
}

#[macro_export]
macro_rules! assert_eq_value_json {
    ($actual:expr, $expected:expr) => {{
        assert_json_eq!($actual, $expected);
    }};
}

#[macro_export]
macro_rules! assert_eq_str_json {
    ($actual:expr, $expected:expr) => {{
        let actual_value: $crate::serde_json::Value =
            $crate::serde_json::from_str($actual).expect("serializing actual str");
        let expected_value: $crate::serde_json::Value =
            $crate::serde_json::from_str($expected).expect("serializing expected str");
        assert_json_eq!(actual_value, expected_value);
    }};
}

#[macro_export]
macro_rules! assert_eq_file_json {
    ($actual:expr, $expected:expr) => {{
        let actual_str = std::fs::read_to_string($actual).expect("reading actual file");
        let expected_str = std::fs::read_to_string($expected).expect("reading expected file");
        let actual_value: $crate::serde_json::Value =
            $crate::serde_json::from_str(&actual_str).expect("serializing actual str");
        let expected_value: $crate::serde_json::Value =
            $crate::serde_json::from_str(&expected_str).expect("serializing expected str");
        assert_json_eq!(actual_value, expected_value);
    }};
}

#[cfg(test)]
mod test {
    use assert_json_diff::assert_json_eq;

    #[test]
    fn test_assert_eq_file_macro_equal() {
        assert_eq_file!(
            "./common/rust/testing/assert/testdata/eq_1.txt",
            "./common/rust/testing/assert/testdata/eq_2.txt"
        );
    }

    #[test]
    #[should_panic(expected = "file buffers not same")]
    fn test_assert_eq_file_macro_not_equal() {
        assert_eq_file!(
            "./common/rust/testing/assert/testdata/eq_1.txt",
            "./common/rust/testing/assert/testdata/not_eq.txt"
        );
    }

    #[test]
    #[should_panic(expected = "No such file or directory")]
    fn test_assert_eq_file_macro_no_file_left() {
        assert_eq_file!(
            "./common/rust/testing/assert/testdata/nonexistent.txt",
            "./common/rust/testing/assert/testdata/eq_1.txt"
        );
    }

    #[test]
    #[should_panic(expected = "No such file or directory")]
    fn test_assert_eq_file_macro_no_file_right() {
        assert_eq_file!(
            "./common/rust/testing/assert/testdata/eq_1.txt",
            "./common/rust/testing/assert/testdata/nonexistent.txt"
        );
    }

    #[test]
    fn test_assert_eq_disorder_str_json_equal() {
        let actual = r#"{ "age": 30, "name": "John"}"#;
        let expected = r#"{"name": "John", "age": 30}"#;
        assert_eq_str_json!(actual, expected);
    }

    #[test]
    fn test_nested_objects() {
        let actual = r#"{"outer": {"inner": "value"}}"#;
        let expected = r#"{"outer": {"inner": "value"}}"#;
        assert_eq_str_json!(actual, expected);
    }

    #[test]
    #[should_panic(
        expected = "is missing from"
    )]
    fn test_mismatched_key_simple_objects() {
        let actual = r#"{"another_key": "value"}"#;
        let expected = r#"{"key": "value"}"#;
        assert_eq_str_json!(actual, expected);
    }

    #[test]
    fn test_equal_json_files() {
        assert_eq_file_json!(
            "common/rust/testing/assert/testdata/eq_1.json",
            "common/rust/testing/assert/testdata/eq_2.json"
        );
    }

    // Checking pretty output
    // The only way to check string
    #[test]
    #[should_panic(
        expected = "\n\njson atoms at path \".outer.inner\" are not equal:\n    lhs:\n        \"value\"\n    rhs:\n        \"mismatched_value\"\n\n"
    )]
    fn test_not_equal_json_files() {
        assert_eq_file_json!(
            "common/rust/testing/assert/testdata/eq_1.json",
            "common/rust/testing/assert/testdata/not_eq.json"
        );
    }

    #[test]
    fn test_equal_nested_yaml() {
        let actual = r#"
        parent:
          child1: value1
          child2:
            grandchild: value2
        "#;

        let expected = r#"
        parent:
          child1: value1
          child2:
            grandchild: value2
        "#;
        assert_eq_str_yaml!(actual, expected);
    }

    #[test]
    #[should_panic(
        expected = "is missing from"
    )]
    fn test_different_wrong_simple_yaml() {
        let actual = "key1: value1";
        let expected = "key2: value2";
        assert_eq_str_yaml!(actual, expected);
    }

    #[test]
    fn test_equal_yaml_files() {
        assert_eq_file_yaml!(
            "common/rust/testing/assert/testdata/eq_1.yaml",
            "common/rust/testing/assert/testdata/eq_2.yaml"
        );
    }

    // Checking pretty output
    // The only way to check string
    #[test]
    #[should_panic(
        expected = "\n\njson atoms at path \".key\" are not equal:\n    lhs:\n        \"value\"\n    rhs:\n        \"mismatched_value\"\n\n"
    )]
    fn test_not_equal_yaml_files() {
        assert_eq_file_yaml!(
            "common/rust/testing/assert/testdata/eq_1.yaml",
            "common/rust/testing/assert/testdata/not_eq.yaml"
        );
    }

    #[test]
    fn test_equal_yaml_values() {
        let actual = "key1: value1";
        let expected = "key1: value1";
        let actual_value: serde_yaml::Value =
            serde_yaml::from_str(actual).expect("serializing actual str");
        let expected_value: serde_yaml::Value =
            serde_yaml::from_str(expected).expect("serializing expected str");
        assert_eq_yaml_value!(actual_value, expected_value);
    }
}
