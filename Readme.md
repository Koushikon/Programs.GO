# Go Command & VS Code Debugging Reference

Here is a structured, technical guide to compiling, running, and debugging Go applications.

## 1. Running a Go Project

In Go, a project is typically defined by the presence of a `go.mod` file, which tracks your module dependencies.

* **`go run .`**
* **Purpose:** Compiles and runs the entire Go module in the current directory.
* **Usage:** Navigate to the directory containing your `main.go` file (and `go.mod` if it's the root) and execute the command. This is the most common way to run a multi-file project during development.


* **`go run [path/to/main/package]`**
* **Purpose:** Runs a project when your entry point is inside a nested directory (a standard Go project layout).
* **Example:** `go run cmd/api/main.go`


* **`go build -o [output-name]`**
* **Purpose:** Compiles the project into a standalone executable binary instead of running it immediately.
* **Example:** `go build -o bin/api cmd/api/main.go` (Creates an executable named `api` in the `bin` folder).



## 2. Running a Single Go File

If you are writing a quick script or testing an isolated concept in a single file that does not depend on other local files in the same directory:

* **`go run [filename].go`**
* **Purpose:** Compiles and executes only the specified file.
* **Example:** `go run main.go` or `go run test_script.go`
* **Note:** If your `main` package is split across multiple files in the same directory (e.g., `main.go` and `helpers.go`), running `go run main.go` will fail because it won't link `helpers.go`. In that case, use `go run .` or `go run *.go`.



## 3. Setting Up Go Debugging in VS Code

Go debugging relies on a tool called **Delve** (`dlv`). VS Code uses Delve under the hood to provide breakpoint debugging, variable inspection, and step-through execution.

### Step 1: Install Prerequisites

1. Open VS Code and install the official **Go extension** (by the Go Team at Google).
2. Open the Command Palette (`Ctrl+Shift+P`).
3. Type and select: **`Go: Install/Update Tools`**.
4. Check the box for `dlv` (and `gopls` if not already installed), then click OK to install the debugger.

### Step 2: Create the `launch.json` Configuration

To debug properly, especially in a structured project (like one with a `cmd/api` directory), you must configure VS Code to know where the entry point is.

1. Go to the **Run and Debug** view in VS Code (`Ctrl+Shift+D`).
2. Click **create a launch.json file** and select **Go Workspace** (or simply Go).
3. Replace the generated contents with the configurations below.

**Standard `launch.json` setup:**

```json
{
    "version": "0.2.0",
    "configurations": [
        {   // For projects
            "name": "Launch Package (Project)",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceFolder}/cmd/api", 
            "env": {
                "PORT": "8080",
                "ENV": "development"
            },
            "showLog": true
        },
        {   // for single files
            "name": "Launch File (Current Open File)",
            "type": "go",
            "request": "launch",
            "mode": "debug",
            "program": "${file}"
        }
    ]
}

```

### Step 3: Understanding the Configuration

* **`"name"`:** The label that appears in the VS Code debug dropdown.
* **`"program": "${workspaceFolder}/cmd/api"`:** This is the most critical line for project debugging. It tells Delve to compile and run the package located at `cmd/api`. Update this path to match wherever your `main.go` file resides.
* **`"program": "${file}"`:** This configuration will compile and debug whichever `.go` file you currently have open and active in the editor.
* **`"env"`:** Inject environment variables required by your application (e.g., database connection strings) directly into the debugging session.

### Step 4: Start Debugging

1. Open your Go code and click in the gutter (to the left of the line numbers) to set a red breakpoint.
2. Go to the **Run and Debug** view.
3. Select **Launch Package (Project)** from the dropdown at the top.
4. Click the green Play button (or press `F5`). The application will start, and execution will pause exactly at your breakpoint.