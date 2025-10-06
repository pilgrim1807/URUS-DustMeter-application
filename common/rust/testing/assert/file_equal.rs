use std::error::Error;
use std::fmt;
use std::io;
use std::fs::File;
use sha2::{Sha256, Digest};

#[derive(Debug)]
struct FileEqualityError(String);

impl fmt::Display for FileEqualityError {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        write!(f, "file mismatch error: {}", self.0)
    }
}

impl Error for FileEqualityError {}

pub fn check_file_equality(path1: &str, path2: &str) -> Result<(), Box<dyn Error>> {
    let mut f1 = File::open(path1)?;
    let mut f2 = File::open(path2)?;

    let mut hasher1 = Sha256::new();
    io::copy(&mut f1, &mut hasher1)?;
    let hash_1 = hasher1.finalize();

    let mut hasher2 = Sha256::new();
    io::copy(&mut f2, &mut hasher2)?;
    let hash_2 = hasher2.finalize();

    if hash_1 != hash_2 {
        return Err(Box::new(FileEqualityError("file buffers not same".into())));
    }
    Ok(())
}

#[cfg(test)]
mod test {
    use super::{check_file_equality};

    #[test]
    fn test_check_file_equality_equal() {
        let result = check_file_equality(
            "./common/rust/testing/assert/testdata/eq_1.txt",
            "./common/rust/testing/assert/testdata/eq_2.txt",
        );

        if let Err(_) = result {
            panic!("expected Ok(...), was: {:?}", result);
        }
    }

    #[test]
    fn test_check_file_equality_not_equal() {
        let result = check_file_equality(
            "./common/rust/testing/assert/testdata/eq_1.txt",
            "./common/rust/testing/assert/testdata/not_eq.txt",
        );

        if let Ok(_) = result {
            panic!("expected Err(...), was: {:?}", result);
        }
    }

    #[test]
    fn test_check_file_equality_no_file() {
        let result = check_file_equality(
            "./common/rust/testing/assert/testdata/eq_1.txt",
            "./common/rust/testing/assert/testdata/nonexistent.txt",
        );

        if let Ok(_) = result {
            panic!("expected Err(...), was: {:?}", result);
        }
    }
}
