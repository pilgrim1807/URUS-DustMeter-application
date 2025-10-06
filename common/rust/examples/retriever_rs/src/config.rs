use config::{Config, ConfigError, Environment};
use serde::Deserialize;

#[derive(Debug, Deserialize, PartialEq)]
pub struct MyConfig {
    // TODO: multiple hosts
    pub scylla_host: String,
}

impl MyConfig {
    pub fn new() -> Result<Self, ConfigError> {
        let mut s = Config::new();
        s.merge(Environment::with_prefix("app"))?;
        s.try_into()
    }
}

#[cfg(test)]
mod test {
    use super::MyConfig;

    #[test]
    fn config_works() {
        std::env::set_var("APP_SCYLLA_HOST", "host1");

        let exp = MyConfig {
            scylla_host: "host1".to_string(),
        };

        let cfg_res = MyConfig::new();

        if let Ok(ref cfg) = cfg_res {
            assert_eq!(&exp, cfg);
        } else {
            panic!("expected Ok(...), was: {:?}", cfg_res);
        }
    }
}
