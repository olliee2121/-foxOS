# Hello olfoxOS OMPK example

This folder is a minimal OMPK v2 package source. It is not pre-signed and must
not be treated as a trusted publisher. Create a local development key pair and
build it with:

```sh
ompk keygen --private local-dev.key --public repo-keys/local-dev.pub
ompk build --source examples/hello-ompk --out dist/hello.ompk \
  --key local-dev.key --key-id local-dev
ompk verify --file dist/hello.ompk --keys repo-keys
```

Keep the private key out of the system image and source repository. A local
key is for testing package signatures, not for signing official OS updates.
The current `install` command stores the verified archive as one file. It does
not yet extract or execute the payload.
