# Interactive lab

The web workbench can run a custom scenario without regenerating static trace
bundles.

1. Open the sidebar and click **+ New experiment**.
2. Edit the scenario JSON in the editor. The schema is version `1.0`; unknown
   fields are rejected.
3. Click **Validate** to check the scenario without running it.
4. Click **Run simulation** (or press Ctrl/Cmd + Enter) to run it through the
   HTTP API and load the resulting trace bundle in the workbench.
5. Close the editor or run another experiment.

The editor also offers **Format**, **Reset**, and **Download**. Download writes
the current scenario JSON to a file.

The API must be running for custom runs. Start it with:

```bash
make serve
```

or, for the full stack:

```bash
make lab
```
