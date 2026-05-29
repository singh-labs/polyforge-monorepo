# DB Utils — Firebase/Firestore Bindings

Shared database utility package providing Firebase/Firestore API bindings.

## Usage

```go
import "github.com/singhAmandeep007/polyforge/libs/go/dbutils"

client, err := dbutils.NewFirebaseClient("my-gcp-project")
if err != nil {
    log.Fatal(err)
}

doc, err := client.GetDocument(ctx, "configs", "main")
```

## Consumers

- `services/control-plane`
- `services/scheduler`
