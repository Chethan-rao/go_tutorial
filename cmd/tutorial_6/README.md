# Tutorial 6: Singleton Logger Framework

This tutorial demonstrates a production-ready logger framework using the singleton pattern with global access, making it simple to use while maintaining thread safety and proper error handling.

## 🚨 Issues Fixed in Original Implementation

### 1. **Global Variable Anti-Pattern**
- **Problem**: Global `logger` variable could cause race conditions and testing difficulties
- **Solution**: Used `sync.Once` for thread-safe singleton initialization

### 2. **Missing Error Handling**
- **Problem**: Logger functions would panic if used before initialization
- **Solution**: Added nil checks with fallback to standard library logging

### 3. **No Thread Safety**
- **Problem**: Concurrent access during initialization could cause issues
- **Solution**: Used `sync.Once` and read-write mutex for thread-safe access

## 🔧 Production-Ready Features

### 1. **Singleton Pattern with Thread Safety**
```go
var (
    instance *zap.SugaredLogger
    once     sync.Once
    mu       sync.RWMutex
)

func Init() {
    once.Do(func() {
        // Initialization code runs only once
    })
}
```

### 2. **Nil-Safe Logging**
All logging functions check if the logger is initialized and fall back to standard library logging if needed:
```go
func safeLog(logFunc func(...interface{}), args ...interface{}) {
    if l := getInstance(); l != nil {
        logFunc(args...)
    } else {
        log.Println(args...) // Fallback to std library
    }
}
```

### 3. **Simple Usage**
```go
// Initialize once at startup
logger.Init()

// Use anywhere in your code
logger.Info("Application started")
logger.Errorf("Error occurred: %v", err)
```

### 4. **Proper Cleanup**
```go
defer func() {
    if err := logger.Sync(); err != nil {
        log.Printf("Failed to sync logger: %v", err)
    }
}()
```

## 🚀 Usage Examples

### Basic Usage
```go
package main

import "go_tutorials/cmd/tutorial_6/internal/logger"

func main() {
    logger.Init()
    logger.Info("Application started")
    
    defer logger.Sync()
    
    // Your application code here
}
```

### Using in Any Package
```go
package api

import "go_tutorials/cmd/tutorial_6/internal/logger"

func Get() {
    logger.Info("API Get method called")
}
```

### Error Logging with Stack Traces
```go
import "github.com/pkg/errors"

func helper1() (int, error) {
    if _, err := helper2(); err != nil {
        return 0, errors.Wrap(err, "helper1 failed")
    }
    return 0, nil
}

// In main or wherever you handle the error
if err != nil {
    logger.Errorf("error occurred:\n%+v", err) // Shows full stack trace
}
```

## 📋 Key Benefits

### 1. **Thread Safety**
- `sync.Once` ensures initialization happens only once
- Read-write mutex protects concurrent access
- No race conditions

### 2. **Simple API**
- No need to pass logger instances around
- Global access from anywhere in the codebase
- Familiar logging interface

### 3. **Production Ready**
- Nil-safe operations
- Proper error handling
- Stack trace support for errors
- Caller information in logs

### 4. **Easy Testing**
- Can be easily mocked or replaced
- No complex dependency injection needed

## ⚠️ Important Notes

1. **Initialization**: Always call `logger.Init()` before using any logging functions.

2. **Thread Safety**: The singleton pattern ensures thread-safe initialization and access.

3. **Cleanup**: Always call `logger.Sync()` on application shutdown to flush buffered logs.

4. **Fallback**: If logger isn't initialized, functions fall back to standard library logging.

## 🔍 Testing Considerations

The singleton logger can be tested easily:
```go
func TestMyFunction(t *testing.T) {
    // Initialize logger for tests
    logger.Init()
    
    // Your test code here
    result := MyFunction()
    
    // Assertions...
}
```

## 🎯 Why This Approach?

This singleton pattern provides:
- **Simplicity**: No need to pass logger instances around
- **Thread Safety**: Proper synchronization with `sync.Once`
- **Production Ready**: Nil checks and proper error handling
- **Familiar**: Global access like your original design
- **Maintainable**: Clean, simple code that's easy to understand

The key improvement is using `sync.Once` for thread-safe initialization while keeping the global access pattern you prefer.
