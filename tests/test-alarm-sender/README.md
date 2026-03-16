# Alarm Sender Test

This test program sends alarms to dds-archive at regular intervals, simulating multiple sensors.

## Usage

```bash
# Run test (default: 3 sensors, 1 second interval)
devspace run test

# Custom interval
devspace run test -interval 2s

# Custom sensors
devspace run test -sensors 5

# Combined
devspace run test -sensors 3 -interval 1s
```

## Clear Database

```bash
devspace run clear-archive
```
