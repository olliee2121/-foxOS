# Local model selection guide

The Model Library is a management view for the local Ollama installation. It lists installed model names and reported sizes, filters the list, and can request a model pull by its Ollama name.

## Selecting a model

Choose a model according to the device's memory, CPU/GPU support, storage capacity, desired context length and the model's licence. A smaller quantized model may be more practical on a low-memory laptop than a larger model. Actual performance varies with quantization, prompt length, context size, memory bandwidth and accelerator support.

Do not assume an advertised parameter count equals the RAM requirement. Check model metadata and use the exact tag from the official Ollama library. Start with a model small enough to fit comfortably while leaving memory for the desktop and other applications.

## Storage and downloads

A model pull can consume several gigabytes and may download in multiple layers. Check free disk space before starting. The current UI reports completion or an error; it does not yet expose a live progress stream or a cancel button. Ollama itself manages downloaded blobs and model storage.

## Cloud models

Cloud model IDs are entered manually in this version. Automatic discovery, provider catalogue browsing and a unified cost estimate are not implemented. A cloud model sends the conversation to the selected provider under that provider's API policies.

## Known limitations

- No model deletion UI is included.
- No per-model memory budget is enforced.
- No automatic hardware benchmark selects a model for the user.
- No inference acceleration claim is made for Vulkan, ROCm, CUDA or OpenCL.
- No model is included in the source ZIP; models remain separate downloads managed by Ollama.
