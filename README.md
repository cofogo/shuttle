# 🚀 Shuttle

**Shuttle** is a lightweight, type-safe Go framework for orchestrating data workflows. It allows you to compose concurrent, dependency-aware jobs using a generic engine, and extend it with domain-specific pipelines for pulling, processing, and pushing data — including seamless S3 integration.

---

## ✨ Features

- 🧱 **Modular job engine** with support for DAG-based dependencies
- ⚙️ **Concurrent job execution** with configurable workers
- 🧩 **Generic processing framework** with type-safe data transformers
- ☁️ **Pluggable architecture** for building ETL flows
- 🗃️ **Out-of-the-box support for S3 uploads**

---

## 📦 Packages

### `shuttle` (root)

Re-exports core types and constructors for easier use:

```go
engine := shuttle.NewEngine()
```

Includes:

- `Engine`, `Action`, `Job`, `WorkItem`
- `NewEngine()`
- `NewProcessor()`

---

### `engine`

The core orchestration layer.

#### Core Types

- **Engine**: Orchestrates job execution with concurrency.
- **Job**: Defines a unit of work and its dependencies.
- **Action**: Interface that performs a single job (`Run(context.Context)`).
- **WorkItem**: A unit of work with a unique ID.

#### Processor

A generic worker that:

- Uses a `JobProvider` to fetch work items
- Uses an `ItemProcessor` to process them concurrently

```go
NewProcessor(jp JobProvider, ip ItemProcessor, concurrency int) Action
```

---

### `pull`

Implements a reusable, generic **DataPull** action.

#### Interfaces

- `DataSource`: Fetches raw data (`[]byte`)
- `DataParser[T]`: Parses raw data into records
- `DataPersister[T]`: Persists each parsed record

```go
NewDataPull("users", source, parser, persister)
```

---

### `push`

Implements a generic **Pusher** for sending processed data.

#### Interfaces

- `ResourceProvider[T]`: Supplies `[]Resource[T]` for a `WorkItem`
- `ResourceProcessor[T]`: Processes each resource
- `StateHandler`: Handles lifecycle hooks (start, success, failure)

```go
NewPusher(provider, processor, stateHandler)
```

> ✅ Type-safe: generic types enforce consistency between providers and processors.

---

### `s3shuttle`

Drop-in support for uploading files to S3.

#### Components

- `Uploader`: Implements `ResourceProcessor[UploadInput]`
- `UploadInput`: Struct with `FilePath` and `S3Key`
- `Config`: Contains AWS region, bucket name, and concurrency

```go
uploader, _ := NewUploader(ctx, Config{Bucket: "my-bucket", Region: "us-west-2"})
```

---

## 🔧 Example Workflow

```go
// 1. Define your actions
pullUsers := pull.NewDataPull("users", mySource, myParser, myPersister)
processFiles := shuttle.NewProcessor(fileJobProvider, filePusher, 5)

// 2. Compose jobs with dependencies
jobs := []shuttle.Job{
    {Name: "pull-users", Action: pullUsers},
    {Name: "upload-files", Action: processFiles, DependsOn: []string{"pull-users"}},
}

// 3. Run the engine
engine := shuttle.NewEngine()
err := engine.Run(ctx, jobs)
```

---

## 📂 Project Structure

```
shuttle/
├── internal/
│   ├── engine/   // Core engine, job model, processor
│   ├── pull/     // Generic data ingestion
│   └── push/     // Generic resource pushing
├── s3shuttle/    // S3 uploader implementation
└── shuttle/      // Public API surface (re-exports)
```

---

## 🚀 Use Cases

- ETL pipelines (extract, transform, load)
- File processing and uploads
- Data ingestion and validation flows
- Distributed task runners with dependencies

## 💡 Examples

### Pulling Data from an API

```go
employeeAction := shuttle.NewDataPull(
    "Employees",
    &parsers.EmployeeDataSource{ReqClient: s.reqClient},
    &parsers.EmployeeParser{},
    &parsers.EmployeePersister{Queries: s.dbClient.Queries},
)

workstationAction := shuttle.NewDataPull(
    "Workstations",
    &parsers.WorkstationDataSource{ReqClient: s.reqClient},
    &parsers.WorkstationParser{},
    &parsers.WorkstationPersister{Queries: s.dbClient.Queries},
)

jobs := []shuttle.Job{
    {Name: "import-employees", Action: employeeAction},
    {Name: "import-workstations", Action: workstationAction},
}

err := shuttle.NewEngine().Run(ctx, jobs)
```

---

### Pushing Files and Data

```go
s3Uploader, _ := s3shuttle.NewUploader(ctx, s3shuttle.Config{...})
fileItemProcessor := shuttle.NewPusher(fileProvider, s3Uploader, fileStateHandler)
dataItemProcessor := shuttle.NewPusher(payloadProvider, dataPoster, dataStateHandler)

filePushAction := shuttle.NewProcessor(fileJobProvider, fileItemProcessor, maxConcurrentUploads)
dataPushAction := shuttle.NewProcessor(dataJobProvider, dataItemProcessor, maxConcurrentDataUploads)

jobs := []shuttle.Job{
    {Name: "push-files", Action: filePushAction},
    {Name: "push-data", Action: dataPushAction, DependsOn: []string{"push-files"}},
}

err := shuttle.NewEngine().Run(ctx, jobs)
```

---

### Implementing Interfaces

#### DataSource, Parser, and Persister

```go
type EmployeeDataSource struct {
    ReqClient *httpmtls.Client
}
func (s *EmployeeDataSource) Fetch(ctx context.Context) ([]byte, error) {
    return s.ReqClient.Get(ctx, "/employees")
}

type EmployeeParser struct{}
func (p *EmployeeParser) Parse(data []byte) ([]EmployeeRecord, error) {
    var list []EmployeeRecord
    err := json.Unmarshal(data, &list)
    return list, err
}

type EmployeePersister struct {
    Queries *sqlc.Queries
}
func (p *EmployeePersister) Persist(ctx context.Context, emp EmployeeRecord) error {
    return p.Queries.InsertOrUpdateEmployee(ctx, ...)
}
```

#### Resource Provider & Processor

```go
type FileResourceProvider struct { Service *Service }
func (p *FileResourceProvider) GetResources(ctx context.Context, item shuttle.WorkItem) ([]shuttle.Resource[s3shuttle.UploadInput], error) {
    // Read files from disk, convert to UploadInput
    return []shuttle.Resource[s3shuttle.UploadInput]{ ... }, nil
}

type APIResourceProcessor struct { ReqClient *httpmtls.Client }
func (p *APIResourceProcessor) ProcessResource(ctx context.Context, resource shuttle.Resource[models.ItemData]) error {
    _, err := p.ReqClient.Post(ctx, "/item", resource.Data)
    return err
}
```

#### State Handlers

```go
type FileUploadStateHandler struct{ Service *Service }
func (h *FileUploadStateHandler) OnWorkItemStart(ctx context.Context, item shuttle.WorkItem) error {
    id, _ := strconv.ParseInt(item.ID(), 10, 64)
    return h.Service.claimForImageUpload(ctx, id)
}
```
