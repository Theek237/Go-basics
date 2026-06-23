# Go Fundamentals & Project Architecture Comparison Guide 
## (Go මූලික සංකල්ප සහ ව්‍යුහ සංසන්දන මාර්ගෝපදේශය)

Go භාෂාව ඉගෙන ගන්නා ආරම්භකයකු ලෙස, විවිධ වීඩියෝ හෝ ප්‍රොජෙක්ට් වල එකම දේ වෙනස් ක්‍රමවලට කර ඇති ආකාරය දැකීමෙන් ව්‍යාකූල වීම සාමාන්‍ය දෙයකි. Go වල එකම කාර්යය කිරීමට ක්‍රම කිහිපයක් තිබිය හැක. මෙම මාර්ගෝපදේශය මඟින් Go හි මූලික සංකල්ප සහ `go_crud` සහ `go_auth` යන ප්‍රොජෙක්ට් දෙකේ ගොඩනැඟීමේ වෙනස්කම් පැහැදිලි කර දෙනු ඇත.

---

## 1. Go මූලික සංකල්ප (Go Fundamentals)

ෆයිල් එකින් එක බැලීමට පෙර, එම ෆයිල් වල භාවිතා වන Go භාෂාවේ ප්‍රධාන සංකල්ප කිහිපයක් තේරුම් ගනිමු.

### A. Packages (පැකේජ)
Go වල සෑම කේත ෆයිල් එකක්ම පටන් ගන්නේ `package <name>` යනුවෙන්. 
- **භාවිතය:** එකම ෆෝල්ඩරයක් ඇතුළත ඇති සියලුම ෆයිල් එකම package එකකට අයත් විය යුතුය.
- **වැදගත්කම:** වෙනත් පැකේජයක ඇති කේතයක් භාවිතා කිරීමට නම් එය `import` කළ යුතුය. උදාහරණයක් ලෙස, `go_crud` හි `config` පැකේජය භාවිතා කිරීමට `crud/internal/config` ලෙස import කරයි.

### B. Structs (ස්ට්‍රක්චර්ස්)
Go වල Classes නැත. ඒ වෙනුවට දත්ත සමූහයක් (properties) එකතු කර තබා ගැනීමට `struct` භාවිතා කරයි.
```go
type Config struct {
    MongoURI   string
    MongoDB    string
    ServerPort string
}
```
මෙහි `Config` යනු දත්ත වර්ගයකි (Type). අපට මෙහි variables සාදා ඒවාට අගයන් ලබා දිය හැක.

### C. Pointers (පොයින්ටර්ස් - `*` සහ `&`)
Go වල ඉතාමත් වැදගත් සංකල්පයකි.
- `&` (Address of Operator): variable එකක මතක ලිපිනය (Memory Address) ලබා ගැනීමට භාවිතා කරයි.
- `*` (Pointer Type / Dereference): මතක ලිපිනයක් ගබඩා කර ගන්නා variable වර්ගයකි.
- **ඇයි පාවිච්චි කරන්නේ?**
  - අපි ශ්‍රිතයකට (function) සාමාන්‍ය variable එකක් යැවූ විට, එහි පිටපතක් (copy) පමණක් යයි. මුල් අගය වෙනස් නොවේ.
  - නමුත් pointer එකක් (`*`) යැවූ විට, මතක ලිපිනය ලැබෙන බැවින්, ශ්‍රිතය ඇතුළත කරන වෙනස්කම් මුල් variable එකටද බලපායි.
  - විශාල Structs කොපි කිරීම මතකය නාස්ති කරන බැවින්, Pointer එකක් භාවිතයෙන් වේගය (performance) වැඩි කරගත හැක.

### D. Receiver Functions / Methods (මෙතඩ්ස්)
Go වල Struct එකකට ශ්‍රිතයන් (functions) සම්බන්ධ කළ හැක. මේවාට Methods යැයි කියනු ලැබේ.
```go
func (r *Repo) Create(ctx context.Context, note Note) (Note, error)
```
මෙහි `(r *Repo)` කොටස **Receiver** ලෙස හඳුන්වයි. මෙයින් අදහස් වන්නේ `Create` ශ්‍රිතය `Repo` කියන struct එකට අයත් ක්‍රියාවක් (method) බවයි. මෙය OOP වල class එකක් ඇතුළත ඇති method එකක් වැනිය.

### E. Context (කොන්ටෙක්ස්ට් - `context.Context`)
Go වල Web requests හසුරුවන විට `context` අත්‍යවශ්‍ය වේ.
- **භාවිතය:** Request එකකට ගතවන කාලය සීමා කිරීමට (Timeout) සහ request එකක් අතරමඟදී cancel වුවහොත් (උදා: user browser tab එක වැසුවහොත්) ඩේටාබේස් ක්‍රියාවලියද නතර කිරීමට (Cancellation) මෙය උපකාරී වේ.
- `context.Background()`: හිස් context එකකි. ප්‍රධාන වශයෙන් startup එකකදී හෝ background tasks සඳහා යොදා ගනී.
- `context.WithTimeout()`: යම් කාල සීමාවකට පසුව (උදා: තත්පර 5) ඉබේම ක්‍රියාවලිය අවසන් වන පරිදි context එකක් නිර්මාණය කරයි.

### F. Error Handling (වැරදි හැසිරවීම)
Go වල `try-catch` නැත. ඒ වෙනුවට ශ්‍රිතයකින් error එකක් අමතර අගයක් (return value) ලෙස ලබා දේ.
```go
cfg, err := config.Load()
if err != nil {
    log.Fatal("Error loading config")
}
```
සෑම විටම error එකක් තිබේදැයි (`err != nil`) පරීක්ෂා කිරීම Go වල සම්ප්‍රදායයි.

---

## 2. ව්‍යුහයන් අතර වෙනස (Architecture Comparison)

ප්‍රොජෙක්ට් දෙකේ කේතයන් ලියා ඇති ආකාරයේ ප්‍රධාන වෙනස මෙසේය:

| ලක්ෂණය | `go_crud` ප්‍රොජෙක්ටය | `go_auth` ප්‍රොජෙක්ටය |
| :--- | :--- | :--- |
| **ක්‍රමය (Pattern)** | **Flat / Direct Setup** | **App Container / Wrapper Pattern** |
| **ආරම්භය (Bootstrap)** | සියලුම සම්බන්ධතා (`db`, `config`) සෘජුවම `main.go` හි සිදු කර වෙන වෙනම Router එකට යවයි. | සියලුම සම්බන්ධතා `app.App` කියන එකම Struct එකක් ඇතුළත ගොනු කර පාලනය කරයි. |
| **MongoDB Driver** | **v2** (`go.mongodb.org/mongo-driver/v2/mongo`) | **v1** (`go.mongodb.org/mongo-driver/mongo`) |
| **Lifecycle** | Disconnect කිරීම් `main.go` එකේ defer හරහා කරයි. | `app.Close()` මෙතඩ් එකක් හරහා පිරිසිදුව සිදු කරයි. |

---

## 3. එක් එක් ෆයිල් එක විස්තරාත්මකව පැහැදිලි කිරීම

දැන් අපි ප්‍රොජෙක්ට් දෙකේම ඇති එක හා සමාන ෆයිල් එකින් එක ගෙන සංසන්දනය කරමු.

### A. Main Entry Point: `cmd/api/main.go`

මෙය ප්‍රොජෙක්ට් එක run කරන ප්‍රධාන දොරටුවයි.

#### 1. [`go_crud/cmd/api/main.go`](file:///c:/Users/theek/OneDrive/Desktop/GO/go_crud/cmd/api/main.go)
- **සිදුවන දේ:**
  1. `config.Load()` මඟින් `.env` ෆයිල් එක කියවා config දත්ත ලබා ගනී.
  2. `db.Connect(cfg)` මඟින් MongoDB එකට සම්බන්ධ වී `client` සහ `database` ලබා ගනී.
  3. `defer db.Disconnect(client)` මඟින් main function එක ඉවර වන විට (server එක shutdown වන විට) database connection එක වසා දැමීමට සකසයි.
  4. `server.NewRouter(database)` මඟින් router එක සාදා ඩේටාබේස් එක router එකට injection කරයි.
  5. `router.Run(addr)` මඟින් server එක startup කරයි.

#### 2. [`go_auth/cmd/api/main.go`](file:///c:/Users/theek/OneDrive/Desktop/GO/go_auth/cmd/api/main.go)
- **සිදුවන දේ:**
  - දැනට මෙහි සෘජුවම `httpserver.NewRouter()` පමණක් සාදා, standard Go `http.Server` එකක් සාදා පෝට් `5000` හි server එක run කරයි.
  - **වෙනස:** මෙහි තවමත් database එකක් හෝ config එකක් සම්බන්ධ කර නැත. වීඩියෝව ඉදිරියට බලන විට, මෙහි `app.New()` භාවිතයෙන් database සම්බන්ධතාවය ලබා ගන්නා ආකාරය ඔබට දැකගත හැකි වනු ඇත.
  - **Timeout එක් කිරීම:** මෙහි `ReadHeaderTimeout: 5 * time.Second` ලෙස සකසා ඇත. මෙය සේවාදායකයේ ආරක්ෂාව (Security) වැඩි කරන ක්‍රමයකි (Slowloris DDoS ප්‍රහාර වැළැක්වීමට).

---

### B. Configuration: `internal/config/config.go`

පරිසර විචල්‍යයන් (Environment Variables - `.env` ෆයිල් එකේ ඇති දේවල්) කියවන ෆයිල් එකයි.

#### 1. [`go_crud/internal/config/config.go`](file:///c:/Users/theek/OneDrive/Desktop/GO/go_crud/internal/config/config.go)
- **කේතය:**
  ```go
  if err := godotenv.Load(); err != nil {
      return Config{}, fmt.Errorf("Failed to load .env")
  }
  ```
- **හැසිරීම:** මෙහි `.env` ෆයිල් එක කියවීමට නොහැකි වුවහොත් (උදාහරණයක් ලෙස ෆයිල් එක නැතිනම්) කෙලින්ම error එකක් ලබා දී ප්‍රොජෙක්ට් එක නවත්වයි (Crash).

#### 2. [`go_auth/internal/config/config.go`](file:///c:/Users/theek/OneDrive/Desktop/GO/go_auth/internal/config/config.go)
- **කේතය:**
  ```go
  _ = godotenv.Load()
  ```
- **හැසිරීම:** මෙහි `_` (Blank Identifier) භාවිතා කර ඇති බැවින්, `.env` කියවීමේදී එන error එක නොසලකා හරියි (Ignore).
- **ඇයි මෙහෙම කරන්නේ? (Production Readiness)**
  - අපි ප්‍රොජෙක්ට් එක Docker, Kubernetes, AWS හෝ Heroku වැනි සැබෑ Server එකක (Production) දානකොට සාමාන්‍යයෙන් `.env` ෆයිල් එකක් පාවිච්චි කරන්නේ නැහැ. ඒ වෙනුවට කෙලින්ම Server එකට Environment Variables ඇතුළත් කරනවා.
  - එවිට `.env` ෆයිල් එකක් නැති නිසා `godotenv.Load()` එක error එකක් දෙනවා.
  - `go_auth` වලදී ඒ error එක ignore කරලා, ඊට පස්සේ `os.Getenv()` මඟින් variables තිබේදැයි බලනවා. variables සියල්ල හිස් නම් පමණක් error එකක් ලබා දෙනවා. මෙය ඉතා උසස් සහ නිවැරදි ක්‍රමයකි.

---

### C. Database Connection: `internal/db/mongo.go`

MongoDB Driver එක හරහා ඩේටාබේස් සම්බන්ධතාවය සාදා ගන්නා ආකාරය.

#### ⚠️ ඉතාමත් වැදගත් වෙනස: MongoDB Driver Version 1 vs Version 2
ප්‍රොජෙක්ට් දෙකේ භාවිතා කර ඇති MongoDB library අනුවාදයන් වෙනස් වේ.
- `go_crud` වල භාවිතා කරන්නේ **MongoDB Driver v2** (`go.mongodb.org/mongo-driver/v2`).
- `go_auth` වල භාවිතා කරන්නේ **MongoDB Driver v1** (`go.mongodb.org/mongo-driver`).

මෙම අනුවාද දෙකේ `mongo.Connect` ශ්‍රිතය ක්‍රියා කරන්නේ වෙනස් ආකාරයකටයි:
- **v1 (`go_auth` හි):** `mongo.Connect(ctx, opts...)` -> මෙහි පළමු parameter එක ලෙස `context` ලබා දිය යුතුය.
- **v2 (`go_crud` හි):** `mongo.Connect(opts...)` -> මෙහි `context` ලබා දෙන්නේ නැත. එය වෙනමම ක්‍රියා කරයි.

#### 1. [`go_crud/internal/db/mongo.go`](file:///c:/Users/theek/OneDrive/Desktop/GO/go_crud/internal/db/mongo.go)
- සම්බන්ධතාවය සඳහා වෙනමම context එකක් හදයි: `ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)`.
- Client එක ලැබුණු පසු, database එක ඇත්තටම වැඩද කියා බැලීමට `client.Ping(ctx, nil)` භාවිතා කරයි.
- අවසානයේ `client` සහ `database` වෙන වෙනම return කරයි.

#### 2. [`go_auth/internal/db/mongo.go`](file:///c:/Users/theek/OneDrive/Desktop/GO/go_auth/internal/db/mongo.go)
- මෙහි `Connect(ctx context.Context, cfg config.Config)` ලෙස පිටතින් context එකක් ලබා ගනී.
- සම්බන්ධතාවයෙන් පසු `client` සහ `database` කෙලින්ම `Mongo` කියන struct එකකට දමා එහි pointer එකක් return කරයි.
  ```go
  type Mongo struct {
      Client *mongo.Client
      DB     *mongo.Database
  }
  ```
- මෙය දත්ත පිරිසිදුව එකම ව්‍යුහයක තබා ගැනීමට උදවු වේ.

---

### D. App Wrapper: `internal/app/app.go` (ඇත්තේ `go_auth` හි පමණි)

මෙය `go_auth` වල දකින්න ලැබෙන අලුත් ෆයිල් එකකි.

- **කේතය:**
  ```go
  type App struct {
      Config config.Config
      MongoClient *mongo.Client
      DB          *mongo.Database
  }
  ```
- **ඇයි මේක පාවිච්චි කරන්නේ?**
  - අපේ මුළු ඇප් එකටම අදාළ සියලුම "හවුල් සම්පත්" (Shared Resources - configuration, database connections, email clients, redis cache) එකම තැනක තබා ගැනීමට මෙම `App` struct එක භාවිතා කරයි.
  - `New(ctx)` ශ්‍රිතය මඟින් config ලෝඩ් කරලා, db කනෙක්ට් කරලා, මුළු ඇප් එකම එක පාර සූදානම් කරලා දෙනවා.
  - `Close(ctx)` ශ්‍රිතය මඟින් ඇප් එක වහනකොට ඉතාමත් පිරිසිදුව ඩේටාබේස් කනෙක්ෂන්ස් වසා දමනවා.
  - **වාසිය:** `main.go` එක ඉතාමත් සරල සහ පිරිසිදු එකක් බවට පත් වේ. සියලුම සංකීර්ණ දේවල් `app` පැකේජය ඇතුළත සැඟවී පවතී (Encapsulation).

---

### E. Router: `internal/server/router.go` vs `internal/httpserver/router.go`

API endpoints සකසන ස්ථානය.

#### 1. [`go_crud/internal/server/router.go`](file:///c:/Users/theek/OneDrive/Desktop/GO/go_crud/internal/server/router.go)
- `NewRouter(database *mongo.Database)` ලෙස සෘජුවම database pointer එක ලබාගෙන, `notes.RegisterRoutes(r, database)` හරහා routes වලට database එක inject කරයි.
- `gin.Default()` භාවිතා කරයි (මෙහි default ලෙස Logger සහ Recovery middlewares ඇතුළත් වේ).

#### 2. [`go_auth/internal/httpserver/router.go`](file:///c:/Users/theek/OneDrive/Desktop/GO/go_auth/internal/httpserver/router.go)
- `gin.New()` භාවිතයෙන් හිස් router එකක් සාදා, පසුව `r.Use(gin.Logger())` සහ `r.Use(gin.Recovery())` ලෙස middlewares වෙන වෙනම එක් කරයි. මෙය router එක වැඩ කරන ආකාරය අපට අවශ්‍ය පරිදි පාලනය කිරීමට උපකාරී වේ.
- දැනට database එකක් ගන්නේ නැත, මන්ද තවමත් authentication endpoints සාදා නොමැති නිසා සහ සේවාදායකයේ සෞඛ්‍යය පරික්ෂා කිරීමට පමණක් `/health` route එක ඇති බැවිනි.

---

### F. CRUD Logic Layer: `internal/notes` (ඇත්තේ `go_crud` හි පමණි)

`go_crud` හි කේතයන් ස්ථර (Layers) 3කට බෙදා ඇත. මෙය ඉතා ජනප්‍රිය මෘදුකාංග සැලසුම් රටාවකි (Layered Architecture):

```
HTTP Request  ──>  Handler (notes_handler.go)  ──>  Repository (notes_repo.go)  ──>  MongoDB
```

1. **`notes_model.go` (Data Structure):**
   - ඩේටාබේස් එකේ සේව් වෙන Note එකේ ව්‍යුහය (`bson` tags) සහ HTTP request එකෙන් ලැබෙන දත්ත වල ව්‍යුහය (`json` tags & validation rules) අඩංගු වේ.
2. **`notes_repo.go` (Repository - Database Layer):**
   - සෘජුවම MongoDB එක සමඟ ගනුදෙනු කරන කේත අඩංගු වේ (Insert, Find, FindOneAndUpdate, Delete).
   - මෙහි ඩේටාබේස් Query හැර වෙනත් කිසිම HTTP හෝ API සම්බන්ධ දෙයක් නැත.
3. **`notes_handler.go` (Handler - HTTP Layer):**
   - API එකට එන requests ලබාගෙන (JSON binding), data validate කර, Repository එකට දත්ත යවා, ලැබෙන පිළිතුර නැවත HTTP Response එකක් (JSON) ලෙස සේවාදායකයාට ලබා දෙයි.
4. **`notes_routes.go` (Router mapping):**
   - Handler එකේ තියෙන functions, endpoints වලට (`GET /notes`, `POST /notes`) සම්බන්ධ කරයි.

---

## 4. `go_auth` ප්‍රොජෙක්ට් එකේ මීළඟට සිදුවන්නේ කුමක්ද?

දැනට `go_auth` හි `app.go` සාදා තිබුණත් එය `main.go` හා සම්බන්ධ කර නැත. ඉදිරි වීඩියෝ වලදී එය මෙසේ සම්බන්ධ වනු ඇත:

```go
// main.go එකේ බලාපොරොත්තු විය හැකි වෙනසක්:
func main() {
    ctx := context.Background()
    
    // 1. මුළු ඇප් එකම ඉනිට් කරනවා
    application, err := app.New(ctx)
    if err != nil {
        log.Fatalf("App initialization failed: %v", err)
    }
    defer application.Close(ctx) // ඇප් එක වහනකොට db එකත් වහනවා

    // 2. Router එකට database එක හෝ මුළු application එකම පාස් කරනවා
    router := httpserver.NewRouter(application.DB)
    
    srv := &http.Server{
        Addr:    ":" + application.Config.ServerPort,
        Handler: router,
    }
    
    // server run කිරීම...
}
```

## සාරාංශය (Summary)

- **`go_crud`** යනු සරල, සෘජු ක්‍රමයකට ලියවුණු ප්‍රොජෙක්ට් එකකි. කුඩා වැඩසටහන් සඳහා මෙය පහසුය.
- **`go_auth`** යනු වඩාත් වෘත්තීයමය (Professional) සහ නිෂ්පාදන මට්ටමේ (Production-ready) ව්‍යුහයකි. එහි ඇප් එකේ සම්පත් `App` struct එකක් හරහා පාලනය වන අතර පරිසර විචල්‍යයන් වඩා ආරක්ෂිතව කියවනු ලබයි.
- **MongoDB Driver අනුවාද වෙනස** නිසා `Connect` වැනි functions වල parameters වෙනස් වී ඇත. කේත ලිවීමේදී ඔබ භාවිතා කරන්නේ v1 ද v2 ද යන්න සැමවිටම සැලකිලිමත් වන්න.
