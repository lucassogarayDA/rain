use serde::{Deserialize, Serialize};
use sha2::{Digest, Sha256};
use std::io::{self, Read};

#[derive(Deserialize)]
struct Request {
    protocol: u32,
    operation: String,
    files: Vec<FileInput>,
}

#[derive(Deserialize)]
struct FileInput {
    name: String,
    path: String,
}

#[derive(Serialize)]
struct Response {
    protocol: u32,
    ok: bool,
    hash: Option<String>,
    error: Option<String>,
}

fn respond(result: Result<String, String>) {
    let response = match result {
        Ok(hash) => Response {
            protocol: 1,
            ok: true,
            hash: Some(hash),
            error: None,
        },
        Err(error) => Response {
            protocol: 1,
            ok: false,
            hash: None,
            error: Some(error),
        },
    };

    // stdout is reserved exclusively for the machine-readable protocol.
    println!("{}", serde_json::to_string(&response).unwrap_or_else(|_| {
        r#"{"protocol":1,"ok":false,"hash":null,"error":"failed to serialize response"}"#.to_string()
    }));
}

fn run(request: Request) -> Result<String, String> {
    if request.protocol != 1 {
        return Err(format!("unsupported protocol version: {}", request.protocol));
    }
    if request.operation != "hash_files" {
        return Err(format!("unsupported operation: {}", request.operation));
    }

    let mut hasher = Sha256::new();
    for file in request.files {
        let contents = std::fs::read(&file.path)
            .map_err(|error| format!("reading {}: {}", file.path, error))?;
        let digest = Sha256::digest(&contents);

        hasher.update(file.name.as_bytes());
        hasher.update([0]);
        hasher.update(digest);
        hasher.update([0]);
    }

    Ok(format!("{:x}", hasher.finalize()))
}

fn main() {
    let mut input = String::new();
    if let Err(error) = io::stdin().read_to_string(&mut input) {
        respond(Err(format!("reading request: {}", error)));
        std::process::exit(1);
    }

    let request: Request = match serde_json::from_str(&input) {
        Ok(request) => request,
        Err(error) => {
            respond(Err(format!("invalid request: {}", error)));
            std::process::exit(1);
        }
    };

    let result = run(request);
    let failed = result.is_err();
    respond(result);
    if failed {
        std::process::exit(1);
    }
}
