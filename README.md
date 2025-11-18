# pf - Print n-th line in File

A simple and efficient command-line utility to print specific lines from a file.

## Features

- ✅ Print multiple lines from a file by line number
- ✅ Automatic deduplication of line numbers
- ✅ Sorted output regardless of input order
- ✅ Input validation (positive integers only)
- ✅ Warning messages for lines not found
- ✅ Comprehensive error handling

## Installation

```sh
go install github.com/user/pf@latest
```

Or build from source:

```sh
git clone https://github.com/user/pf.git
cd pf
go build
```

## Usage

```sh
pf <file> <line_number> [<line_number> ...]
```

### Arguments

- `<file>`: Path to the file to read
- `<line_number>`: One or more positive integers representing line numbers to print

### Examples

Print line 5 from a file:
```sh
pf myfile.txt 5
```

Print multiple lines (1, 3, and 5):
```sh
pf myfile.txt 1 3 5
```

Print lines in any order (output will be sorted):
```sh
pf myfile.txt 10 5 2
```

Duplicate line numbers are automatically removed:
```sh
pf myfile.txt 3 3 5  # Line 3 will only be printed once
```

## Error Handling

The program validates all inputs and provides clear error messages:

- **Invalid line number**: Non-numeric values are rejected
- **Negative or zero line numbers**: Only positive integers are accepted
- **Non-existent file**: Clear error message if file cannot be opened
- **Lines not found**: Warnings are printed to stderr for line numbers beyond file length

## Testing

Run the test suite:

```sh
go test -v
```

## License

MIT
