# MongoDB Module

MongoDB client with a thin repository API. Wraps the official `mongo-driver/v2`.

## When to use

Use `MongoModule` when you need:

- A document-oriented data model with flexible schemas
- Aggregation pipelines for analytics or reporting
- Native support for nested objects and arrays
- Horizontal scaling (sharding) or replica sets

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `MONGO_URI` | `mongodb://localhost:27017` | Connection string (supports authentication and replica sets) |
| `MONGO_DB` | `nexgou` | Default database name |

## API Reference

### `MongoService`

| Method | Signature | Description |
|--------|-----------|-------------|
| `Collection` | `(name string) *mongo.Collection` | Get a collection from the default database |
| `DB` | `(name string) *mongo.Database` | Get a different database |
| `InsertOne` | `(ctx, col, doc any) (any, error)` | Insert a document; returns `InsertedID` |
| `InsertMany` | `(ctx, col, docs []any) ([]any, error)` | Insert multiple documents |
| `FindOne` | `(ctx, col, filter bson.M, result any) error` | Find first matching document |
| `Find` | `(ctx, col, filter bson.M, results any) error` | Find all matching documents |
| `FindByID` | `(ctx, col, id any, result any) error` | Find by `_id` |
| `UpdateOne` | `(ctx, col, filter, update bson.M) (matched, modified int64, err error)` | Update first match |
| `UpdateMany` | `(ctx, col, filter, update bson.M) (matched, modified int64, err error)` | Update all matches |
| `DeleteOne` | `(ctx, col, filter bson.M) (int64, error)` | Delete first match |
| `DeleteMany` | `(ctx, col, filter bson.M) (int64, error)` | Delete all matches |
| `CountDocuments` | `(ctx, col, filter bson.M) (int64, error)` | Count matching documents |
| `Aggregate` | `(ctx, col, pipeline, results any) error` | Run an aggregation pipeline |
| `CreateIndex` | `(ctx, col, keys bson.D, opts) (string, error)` | Create an index |
| `Client` | `() *mongo.Client` | Access the underlying client |

## Practical Usage

### 1. Insert a document

```go
type User struct {
    ID    primitive.ObjectID `bson:"_id,omitempty"`
    Name  string             `bson:"name"`
    Email string             `bson:"email"`
}

func (r *UserRepo) Create(ctx context.Context, user User) (string, error) {
    col := r.mongo.Collection("users")
    id, err := r.mongo.InsertOne(ctx, col, user)
    if err != nil {
        return "", err
    }
    return id.(primitive.ObjectID).Hex(), nil
}
```

### 2. Find one document

```go
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*User, error) {
    col := r.mongo.Collection("users")
    var user User
    err := r.mongo.FindOne(ctx, col, bson.M{"email": email}, &user)
    if err == mongo.ErrNoDocuments {
        return nil, nil
    }
    return &user, err
}
```

### 3. Find multiple with filter

```go
func (r *UserRepo) FindActive(ctx context.Context) ([]User, error) {
    col := r.mongo.Collection("users")
    var users []User
    err := r.mongo.Find(ctx, col, bson.M{"active": true}, &users)
    return users, err
}
```

### 4. Update a document

```go
func (r *UserRepo) Activate(ctx context.Context, id primitive.ObjectID) error {
    col := r.mongo.Collection("users")
    _, _, err := r.mongo.UpdateOne(ctx, col,
        bson.M{"_id": id},
        bson.M{"$set": bson.M{"active": true}},
    )
    return err
}
```

### 5. Aggregation pipeline

```go
func (r *OrderRepo) TotalByUser(ctx context.Context) ([]bson.M, error) {
    col := r.mongo.Collection("orders")
    pipeline := []bson.M{
        {"$group": bson.M{"_id": "$user_id", "total": bson.M{"$sum": "$amount"}}},
        {"$sort": bson.M{"total": -1}},
    }
    var results []bson.M
    err := r.mongo.Aggregate(ctx, col, pipeline, &results)
    return results, err
}
```

### 6. Module wiring

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.ConfigModule,
        nexgou.LogModule,
        nexgou.MongoModule,
    },
    Providers: []any{NewUserRepo},
})
```

---

# Módulo MongoDB

Cliente MongoDB v2 con API de repositorio. Envuelve el driver oficial `mongo-driver/v2`.

## Cuándo usarlo

Usa `MongoModule` cuando necesites:

- Modelo de datos orientado a documentos con esquemas flexibles
- Pipelines de agregación para analítica o reportes
- Soporte nativo para objetos anidados y arrays
- Escalado horizontal (sharding) o replica sets

## Configuración

| Variable | Por defecto | Descripción |
|----------|-------------|-------------|
| `MONGO_URI` | `mongodb://localhost:27017` | Cadena de conexión (admite autenticación y replica sets) |
| `MONGO_DB` | `nexgou` | Nombre de la base de datos por defecto |

## Referencia de API

### `MongoService`

| Método | Firma | Descripción |
|--------|-------|-------------|
| `Collection` | `(name string) *mongo.Collection` | Obtener una colección de la base de datos por defecto |
| `DB` | `(name string) *mongo.Database` | Obtener una base de datos diferente |
| `InsertOne` | `(ctx, col, doc any) (any, error)` | Insertar un documento; devuelve `InsertedID` |
| `InsertMany` | `(ctx, col, docs []any) ([]any, error)` | Insertar múltiples documentos |
| `FindOne` | `(ctx, col, filter bson.M, result any) error` | Buscar el primer documento coincidente |
| `Find` | `(ctx, col, filter bson.M, results any) error` | Buscar todos los documentos coincidentes |
| `FindByID` | `(ctx, col, id any, result any) error` | Buscar por `_id` |
| `UpdateOne` | `(ctx, col, filter, update bson.M) (matched, modified int64, err error)` | Actualizar el primer coincidente |
| `UpdateMany` | `(ctx, col, filter, update bson.M) (matched, modified int64, err error)` | Actualizar todos los coincidentes |
| `DeleteOne` | `(ctx, col, filter bson.M) (int64, error)` | Eliminar el primer coincidente |
| `DeleteMany` | `(ctx, col, filter bson.M) (int64, error)` | Eliminar todos los coincidentes |
| `CountDocuments` | `(ctx, col, filter bson.M) (int64, error)` | Contar documentos coincidentes |
| `Aggregate` | `(ctx, col, pipeline, results any) error` | Ejecutar una pipeline de agregación |
| `CreateIndex` | `(ctx, col, keys bson.D, opts) (string, error)` | Crear un índice |
| `Client` | `() *mongo.Client` | Acceso al cliente subyacente |

## Uso práctico

### 1. Insertar un documento

```go
type User struct {
    ID    primitive.ObjectID `bson:"_id,omitempty"`
    Name  string             `bson:"name"`
    Email string             `bson:"email"`
}

func (r *UserRepo) Create(ctx context.Context, user User) (string, error) {
    col := r.mongo.Collection("users")
    id, err := r.mongo.InsertOne(ctx, col, user)
    if err != nil {
        return "", err
    }
    return id.(primitive.ObjectID).Hex(), nil
}
```

### 2. Buscar uno por filtro

```go
func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*User, error) {
    col := r.mongo.Collection("users")
    var user User
    err := r.mongo.FindOne(ctx, col, bson.M{"email": email}, &user)
    if err == mongo.ErrNoDocuments {
        return nil, nil
    }
    return &user, err
}
```

### 3. Buscar múltiples

```go
func (r *UserRepo) FindActive(ctx context.Context) ([]User, error) {
    col := r.mongo.Collection("users")
    var users []User
    err := r.mongo.Find(ctx, col, bson.M{"active": true}, &users)
    return users, err
}
```

### 4. Actualizar un documento

```go
func (r *UserRepo) Activate(ctx context.Context, id primitive.ObjectID) error {
    col := r.mongo.Collection("users")
    _, _, err := r.mongo.UpdateOne(ctx, col,
        bson.M{"_id": id},
        bson.M{"$set": bson.M{"active": true}},
    )
    return err
}
```

### 5. Pipeline de agregación

```go
func (r *OrderRepo) TotalByUser(ctx context.Context) ([]bson.M, error) {
    col := r.mongo.Collection("orders")
    pipeline := []bson.M{
        {"$group": bson.M{"_id": "$user_id", "total": bson.M{"$sum": "$amount"}}},
        {"$sort": bson.M{"total": -1}},
    }
    var results []bson.M
    err := r.mongo.Aggregate(ctx, col, pipeline, &results)
    return results, err
}
```

### 6. Configuración de módulo

```go
var AppModule = nexgou.Module(nexgou.ModuleOptions{
    Imports: []nexgou.IModule{
        nexgou.ConfigModule,
        nexgou.LogModule,
        nexgou.MongoModule,
    },
    Providers: []any{NewUserRepo},
})
```
