# Stateful signature test vectors

These known-answer test files are copied unchanged from
[liboqs](https://github.com/open-quantum-safe/liboqs) 0.17.0,
`tests/KATs/sig_stfl/` (MIT License). The liboqs-go tests use the `pk`, `msg`
and `sm` (signature) fields to check `oqs.StatefulSignature.Verify`.

| File | liboqs algorithm |
|---|---|
| `XMSS-SHA2_10_256.rsp` | `XMSS-SHA2_10_256` |
| `XMSSMT-SHA2_20-2_256.rsp` | `XMSSMT-SHA2_20/2_256` |
| `LMS_SHA256_H5_W8.rsp` | `LMS_SHA256_H5_W8` |
| `LMS_SHA256_H5_W8_H5_W8.rsp` | `LMS_SHA256_H5_W8_H5_W8` |
