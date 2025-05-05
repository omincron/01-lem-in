# Ant Colony Pathfinding Visualizer

This project is an ant colony pathfinding visualizer built using **Go** for the pathfinding algorithm and **Python (Pygame)** for visualization.

## Table of Contents
- [Overview](#overview)
- [Installation](#installation)
- [Usage](#usage)
- [File Structure](#file-structure)
- [Example Input & Output](#example-input--output)
- [Troubleshooting](#troubleshooting)
- [Credits](#credits)

## Overview
This program simulates ants finding the optimal path in a colony using a custom algorithm. The **Go** program processes the input file and outputs the ant movements in `output.txt`. The **Python (Pygame)** script then visualizes the movements.

## Installation
### Prerequisites
- **Go** (1.19+ recommended) → [Download Go](https://go.dev/doc/install)
- **Python** (3.10 recommended) → [Download Python](https://www.python.org/downloads/)
- **Pygame** (for visualization)
  ```sh
  pip install pygame
  ```

## Usage
### **Step 1: Run the Go Pathfinding Program**
```sh
go run . example00.txt
```
This generates an `output.txt` file with the ant movements.

### **Step 2: Run the Python Visualizer**
Activate your virtual environment and run the visualizer with the generated output file:
```sh
source venv/bin/activate
python antVisualiser.py output.txt
deactivate
```
This opens a Pygame window displaying the ant movements by pressing the right arrow key.
Deactivate to close the venv

## File Structure
```
LEM-IN/
├── colony/               # Handles colony structure and file parsing
│   ├── colonyStruct.go
│   ├── createColony.go
│   ├── fileDataStruct.go
│   ├── helpers.go
├── examples/             # Example input files
├── moves/                # Handles ant movement logic
│   ├── generateAntMoves.go
│   ├── helpers.go
│   ├── sortAntMoves.go
├── paths/                # Handles pathfinding logic
│   ├── findAllPaths.go
│   ├── findOptimalGroup.go
│   ├── groupPaths.go
│   ├── helpers.go
├── antVisualiser.py      # Python visualization script
├── createOutput.go       # Handles output file generation
├── go.mod                # Go module file
├── main.go               # Go program entry point
├── README.md             # Project documentation
```

## Example Input & Output
### **Input (example00.txt)**
```
4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1
```

### **Generated Output (output.txt)**
```
L1-2
L1-3 L2-2
L1-1 L2-3 L3-2
L2-1 L3-3 L4-2
L3-1 L4-3
L4-1
```

## Troubleshooting
### **1. Python Script Not Running (Pygame Import Error)**
- Ensure you have **Pygame** installed:
  ```sh
  pip install pygame
  ```

### **2. `invalid ants input` Error in Go Program**
- Your input file may have **Windows-style line endings (`\r` instead of `\n`)**. Fix it using:
  ```sh
  dos2unix example00.txt
  ```
  or manually resave the file as **UTF-8 without BOM** in a text editor.

### **3. `output.txt` Not Found**
- Ensure `example00.txt` exists and is correctly formatted before running the Go program.

## Credits
- **Go Algorithm**: Custom pathfinding logic
- **Pygame Visualization**: Python script for animated visualization
- **Contributors**: Gpatoula, Cemvalot, Pkalliag

---


