use std::collections::HashMap;

use lazy_static::lazy_static;
use serde::Deserialize;

#[derive(Debug, Deserialize, Clone)]
pub struct Image {
    pub name: String,
    pub tag: String,
}

lazy_static! {
    static ref IMAGES: HashMap<String, Image> =
        serde_yaml::from_str(include_str!("./images.yaml")).unwrap();
}

pub fn get_image(id: &str) -> Result<&Image, String> {
    IMAGES
        .get(id)
        .ok_or(format!("failed to get '{}' image", id))
}

#[cfg(test)]
mod test {
    use super::get_image;

    #[test]
    fn test_it_works() {
        get_image("postgres").unwrap();
    }
}
