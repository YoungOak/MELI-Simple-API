# MELI Simple API

This project describes a simple API used to compare different hypothetical products on multiple fields. The output of this project is a binary and container to be easily deployed and used by different distribution stacks (VM's, K8s, etc)

> GenAI was used to generate initial mockup based on this README.md file, and to help generate tests. Most of the "middle" development was done manually to ensure logic and structure made sense, with ocational intervention from the Agent to refactor based on changes to structures and functions.

## Thechnologies

This project uses:

- The Golang language version 1.24
- The [`huma`](https://huma.rocks) framework for REST APIs, which supports generating OpenAPI 3 specs and schemas
- Docker for easy packaging, distribution and usage of the final API
- Warp (Terminal with Agentic helper and editor)

## API

### Data

The data used in this API comprehends a small compendium of laptops with the following fields:
- Name
- Image URL (mocked url, no real images)
- Brand
- Description
- Price (In MXN)
- Rating (from 0 to 5, real numbers only)
- Specifications
    - CPU (name and version)
    - RAM Capacity (in GB)
    - Storage Capacity (in GB)
    - GPU (name and version if applies)
    - Screen Size (in inches)

All items data is stored under `item_db.json`

### Design

This API architecture is layered:

1. Service layer: The API contract in the form of the RESTfull implementation.
    - Files:
        - `service.go`: Defines the server startup and how endpoints handle inputs and respond with outputs.
        - `service_test.go`: Verifies inputs are correctly processed and outputs are passed along.
2. Logic layer: The methods that perform steps based on inputs to obtain certain outputs.
    - Files:
        - `logic.go`: Defines how inputs are used to produce outputs.
        - `logic_test.go`: Verifies logic behavior is consistent and can handle edge cases.
3. Data layer: The part of the API that ensures a data source and handling.
    - Files:
        - `data.go`: Defines how data is accessed and how it is defined.

### Endpoints

- `/compare`

    This endpoint takes in a list of at least two items, and returns a table of all item details to compare. Any items asked for but not present in the DB will not be included in the response. Only when all items asked for are not found will there be a NotFound response.

```mermaid
sequenceDiagram
    actor Caller
    box API
    participant Service
    participant Logic@{"type":"queue"}
    participant DataAccess@{"type":"database"}
    end

    Caller ->> Service: GET<br>/compare<br>["name1", "..."]
    Service ->> Logic: compare(["name1", "..."])
    loop per product name
        Logic ->> DataAccess: get named
        alt Found
            DataAccess ->> Logic: {"name1", "..."}
        else Not Found 
            DataAccess -->> Logic: nil
        end
    end
    Logic ->> Service: columns: ["Name", ...]<br>items: [{...}, ...]
    Service ->> Caller: Code: 200 <br>Body: {"summary":{...}},"items":[...]}
```

- `/list`

    This endpoint will return all available items to compare. Mainly for an easy way to identify which items can be compared.

```mermaid
sequenceDiagram
    actor Caller
    box API
    participant Service
    participant Logic@{"type":"queue"}
    participant DataAccess@{"type":"database"}
    end
    
    Caller ->> Service: GET<br>/list
    Service ->> Logic: listAll()
    Logic ->> DataAccess: get only names
    DataAccess ->> Logic: ["name1", "..."]
    Logic ->> Service: ["name1", "..."]
    Service ->> Caller: Code: 200 <br>Body: ["name1", "..."]
```

- `/docs`

    This is provided by default by the `huma` framework to serve as an API schema usage guide.

## Developing

For quick interaction with the application you can build and run with:
```sh
bash ./run.sh
```

And once the app is running:
```sh
bash ./test.sh
```

For a quick docker build and test of the API you can execute:
```sh
bash ./compose.sh
```

> Note: Depending on the OS the exposed port from the docker-compose containers may not be accessible from the main host (like when docker is run in a VM)
