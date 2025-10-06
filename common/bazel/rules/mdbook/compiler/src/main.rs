use clap::Parser;
use log::info;
use mdbook::{
    config::{BookConfig, BuildConfig},
    Config, MDBook,
};

#[derive(Parser, Debug)]
struct Args {
    /// Input, book src root dir
    #[clap(short)]
    input: String,

    /// Output, book build out dir
    #[clap(short)]
    output: String,
}

fn main() {
    env_logger::init();
    let args: Args = Args::parse();

    info!("building mdbook: {} -> {}", args.input, args.output);

    let mut conf = Config::default();
    conf.book = BookConfig {
        src: args.input.as_str().into(),
        ..BookConfig::default()
    };
    conf.build = BuildConfig {
        build_dir: args.output.as_str().into(),
        ..BuildConfig::default()
    };

    let md = MDBook::load_with_config(".", conf).expect("Unable to load the book");
    md.build().expect("Building failed");
}
