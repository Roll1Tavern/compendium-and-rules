use compendium_and_rules::{config::Config, router::create_router};

#[tokio::main]
async fn main() {
    let config = Config::from_env().expect("invalid configuration");

    let listener = tokio::net::TcpListener::bind(config.address())
        .await
        .expect("failed to bind address");

    println!("compendium-and-rules listening on {}", config.address());

    axum::serve(listener, create_router())
        .await
        .expect("server error");
}
