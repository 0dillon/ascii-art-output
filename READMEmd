# ASCII Art Generator with File Output (Go)

A command-line application written in **Go** that converts text into **ASCII art** using banner font files.
This version also allows saving the generated ASCII art **directly to a file**.

---

## Features

* Convert text into ASCII art
* Supports multiple banner styles
* Save ASCII art output to a file
* Supports multi-line input (`\n`)
* Simple command-line interface
* Lightweight and fast

---

## Project Structure

```
.
├── main.go
├── banners/
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
└── README.md
```

### banners/

The `banners/` directory contains ASCII font definitions used to render characters.

Each banner file contains ASCII representations of printable characters.

---

## Requirements

* Go **1.18+**

Check your Go installation:

```
go version
```

---

## Usage

```
go run . [OPTION] [STRING] [BANNER]
```

### Parameters

| Parameter | Description                                  |
| --------- | -------------------------------------------- |
| `OPTION`  | Optional output flag `--output=<filename>`   |
| `STRING`  | Text to convert into ASCII art               |
| `BANNER`  | Banner style (optional, default: `standard`) |

---

## Examples

### Basic ASCII Art

```
go run . hello
```

Uses the **standard** banner.

---

### Specify Banner Style

```
go run . hello shadow
```

---

### Save Output to File

```
go run . --output=result.txt hello
```

This saves the ASCII art into **result.txt** instead of printing it to the terminal.

---

### Save Output with Banner Style

```
go run . --output=result.txt hello thinkertoy
```

---

### Multi-line Input

```
go run . "hello\nworld"
```

---

## Example Output

```
 _   _      _ _       
| | | | ___| | | ___  
| |_| |/ _ \ | |/ _ \ 
|  _  |  __/ | | (_) |
|_| |_|\___|_|_|\___/
```

---

## Error Handling

The program checks for:

* Invalid number of arguments
* Incorrect option format
* Missing banner files
* File writing errors

Example error message:

```
Usage: go run . [OPTION] [STRING] [BANNER]
EX: go run . --output=<fileName.txt> something standard
```

---

## Supported Banner Styles

Available styles:

* `standard`
* `shadow`
* `thinkertoy`

You can add more by placing additional `.txt` banner files in the `banners/` directory.

---

## How It Works

1. Reads command-line arguments.
2. Loads the selected banner file.
3. Converts each character of the input string into ASCII art.
4. Combines the lines to build the final output.
5. Prints the result to the terminal or writes it to a file if `--output` is used.

Each character in the banner file occupies **8 lines**.

---

## License

This project is open-source and intended for **educational purposes**.

---

## Author
>Dillon Ofili

Built in **Go** to practice:

* CLI development
* File I/O
* String manipulation
* ASCII rendering
