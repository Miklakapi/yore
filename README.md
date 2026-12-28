<p align="center">
  <img src="docs/images/yore-logo.svg" alt="Yore — Your days of yore." width="360">
</p>

[![license](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
![docker](https://img.shields.io/badge/runs_in-Docker-green)
![language](https://img.shields.io/badge/language-Go_1.27.5-blue)
![version](https://img.shields.io/github/v/tag/Miklakapi/yore)

A small self-hosted app for monthly reports, written in Go.

**Yore turns InfluxDB data into simple monthly reports: time at home, at work and at the computer, commute time and power usage.**

It is not a dashboard: there are no live values or charts. Once a month it sums up the last one and compares it with the month before.

<p align="center">
  <img src="docs/images/report.png" alt="A monthly report with sample data">
</p>

## Documentation

- [Installation](docs/installation.md)
- [Configuration](docs/configuration.md)

## Features

- A report for every month, created on the 1st and kept
- Preview of the month in progress
- Time in a state with the longest session, number of times, trips, counter usage, energy from power, minimum, maximum and average
- Home Assistant entities by their names, and any other InfluxDB series
- Comparison with the month before, and totals of usage and energy
- Past months are reported on the first visit, as far as InfluxDB remembers
- One password, with a block after failed attempts
- Logs to Grafana Loki
- Layout for phones and desktops
- One SQLite file and one YAML file

## Technologies

- Go 1.27.5
- InfluxDB 2
- SQLite
- Lit, without a build step
