# PW2 — веб-калькулятор валових викидів

## Призначення

Веб-застосунок для розрахунку **валових викидів шкідливих речовин у вигляді суспендованих твердих частинок** при спалюванні вугілля, мазуту та природного газу. Користувач вводить обсяги палива, отримує показники емісії (г/ГДж) та валові викиди (т).

## Технічний стек

- **Мова:** Go 1.23
- **Сервір:** стандартна бібліотека `net/http`
- **Шаблони:** `html/template`, шаблони та статика вбудовані в бінарник через `embed`

## Структура проєкту

| Компонент | Опис |
|-----------|------|
| `main.go` | Точка входу, маршрутизація, embed шаблонів і static, сервер на порту 8080 |
| `handlers/handlers.go` | HTTP-обробник POST `/submit`: парсинг форми, виклик розрахунків, відповідь у JSON |
| `service/emission.go` | Розрахункові формули: емісія та валовий викид для вугілля (ГР), мазуту (40), природного газу (Уренгой–Ужгород) |
| `templates/calculator.html` | Одна сторінка: форма (3 поля + кнопка) та блок результатів; відправка через `fetch`, результат підставляється в DOM |
| `static/pw2/css/style.css` | Стилі інтерфейсу (темний фон, помаранчеві підписи, сині блоки результатів) |

## Маршрути

- **GET /** — сторінка калькулятора (HTML).
- **POST /submit** — тіло: `application/x-www-form-urlencoded` з полями `count_of_coal`, `count_of_oil`, `count_of_gas`; відповідь: JSON з полями `emission_coal`, `gross_emission_coal`, `emission_oil`, `gross_emission_oil`, `emission_gas`, `gross_emission_gas`.
- **GET /static/** — роздача вбудованих статичних файлів (CSS).

## Запуск

```bash
go run .
```

Сервер слухає **http://localhost:8080**.

## Вхідні дані та одиниці

- Вугілля: Донецьке газове марки ГР — маса в **т**.
- Мазут: високосірчистий марки 40 — маса в **т**.
- Газ: природний газ (Уренгой–Ужгород) — об’єм у **м³**.

У відповіді: показник емісії в **г/ГДж**, валовий викид у **т**.

---

## Функції, структури та зв’язки

### Пакети та залежності

```
main (pw2)
  ├── embed: templates/calculator.html, all:static
  ├── html/template, net/http, io/fs
  └── pw2/handlers

handlers
  ├── encoding/json, net/http, strconv, strings
  └── pw2/service

service
  └── math
```

- **main** реєструє маршрути та запускає сервер; використовує лише **handlers**.
- **handlers** парсить форму, викликає **service**, формує JSON; не залежить від **main**.
- **service** містить лише розрахункові функції та залежить тільки від **math**.

---

### Структури даних

| Пакет    | Тип / змінна       | Призначення |
|----------|--------------------|-------------|
| handlers | `EmissionResponse` | Структура JSON-відповіді для POST `/submit`. Поля: `EmissionCoal`, `GrossEmissionCoal`, `EmissionOil`, `GrossEmissionOil`, `EmissionGas`, `GrossEmissionGas` (float64), теги `json:"emission_coal"` тощо. |
| main     | `calculatorHTML`   | `[]byte` — вбудований HTML шаблон (embed). |
| main     | `staticFS`        | `embed.FS` — вбудована директорія `static/` (embed). |

---

### Функції по пакетах

**main**

| Функція | Опис |
|---------|------|
| `main()` | Парсить шаблон з `calculatorHTML`, налаштовує `FileServer` для `/static/`, реєструє `GET /` (вивід шаблону) та `POST /submit` → `handlers.SubmitHandler`, запускає `ListenAndServe(":8080", nil)`. |

**handlers**

| Функція | Вхід | Вихід | Опис |
|---------|------|-------|------|
| `SubmitHandler(w, r)` | `http.ResponseWriter`, `*http.Request` | — | Обробник POST `/submit`: перевіряє метод; викликає `r.ParseForm()`; читає `count_of_coal`, `count_of_oil`, `count_of_gas` через `PostFormValue` і перетворює їх у float за допомогою `parseFloat`; викликає шість функцій з пакета `service`; заповнює `EmissionResponse` і відправляє його як JSON. У разі помилки парсингу форми повертає 400. |
| `parseFloat(s, defaultVal)` | `s string`, `defaultVal float64` | `float64` | Допоміжна (приватна в пакеті): обрізає пробіли, замінює кому на крапку, прибирає пробіли в числі; викликає `strconv.ParseFloat`; при помилці або порожньому рядку повертає `defaultVal`. |

**service**

| Функція | Вхід | Вихід | Опис |
|---------|------|-------|------|
| `CalculateEmissionCoal()` | — | `float64` | Показник емісії твердих частинок для вугілля (г/ГДж); константи: теплота згоряння 20.47, зольність, ефективність очищення 0.985 тощо. |
| `CalculateGrossEmissionCoal(n)` | `numberOfCoal float64` | `float64` | Валовий викид для вугілля (т): використовує `CalculateEmissionCoal()` та кількість палива. |
| `CalculateEmissionOil()` | — | `float64` | Показник емісії для мазуту (г/ГДж); константи для мазуту 40. |
| `CalculateGrossEmissionOil(n)` | `numberOfOil float64` | `float64` | Валовий викид для мазуту (т). |
| `CalculateEmissionGas()` | — | `float64` | Показник емісії для газу (г/ГДж); для газу формула дає 0. |
| `CalculateGrossEmissionGas(n)` | `numberOfGas float64` | `float64` | Валовий викид для газу (т). |

Усі функції в **service** округляють результат до двох знаків після коми (`math.Round(·*100)/100`).

---

### Потік даних та виклики

**GET /**  
Клієнт → сервер → змінна `tmpl` (шаблон "calculator") → `ExecuteTemplate(w, "calculator", nil)` → HTML у відповідь.

**POST /submit**  
Клієнт (форма: `count_of_coal`, `count_of_oil`, `count_of_gas`) → `SubmitHandler` → `ParseForm()` → `PostFormValue` + `parseFloat` → отримуємо `coal`, `oil`, `gas` (float64). Далі виклики:

- `service.CalculateEmissionCoal()`
- `service.CalculateGrossEmissionCoal(coal)`
- `service.CalculateEmissionOil()`
- `service.CalculateGrossEmissionOil(oil)`
- `service.CalculateEmissionGas()`
- `service.CalculateGrossEmissionGas(gas)`

Результати збираються в `EmissionResponse` → `json.NewEncoder(w).Encode(resp)` → клієнт отримує JSON.

**Схема зв’язків**

```
[Браузер]
    │ GET /
    ▼
[main: анонімний handler] ──► template.ExecuteTemplate ──► HTML
    │
    │ POST /submit (form: count_of_coal, count_of_oil, count_of_gas)
    ▼
[handlers.SubmitHandler]
    │ ParseForm, PostFormValue
    │ parseFloat(coal), parseFloat(oil), parseFloat(gas)
    ▼
[service] CalculateEmissionCoal, CalculateGrossEmissionCoal(coal),
          CalculateEmissionOil, CalculateGrossEmissionOil(oil),
          CalculateEmissionGas, CalculateGrossEmissionGas(gas)
    │
    ▼
[handlers] EmissionResponse ──► JSON ──► [Браузер]
```

Зв’язок між модулями: **main** використовує лише **handlers**; **handlers** використовує **service**; **service** не залежить від інших пакетів проєкту. Бізнес-логіка зосереджена в **service**, обробка HTTP і форматування відповіді — в **handlers**.
