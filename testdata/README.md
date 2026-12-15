# Test fixtures

Each `.hex` file holds one frame (length header included) as a hex string.

| File | Origin |
|------|--------|
| `spec_example.hex` | The example packet from the official Wialon Retranslator v1.0 specification |
| `image_block.hex` | Synthetic packet with a type 6 (image) block |
| `sample_basic.hex` | Synthetic, device-style packet with a position and two doubles |
| `sample_avl_inputs.hex` | Synthetic, device-style packet with `avl_inputs` and several doubles |
| `sample_many_params.hex` | Synthetic, device-style packet with 43 blocks of mixed types and hidden flags |

The `sample_*` files were derived from real traffic and anonymized: identifiers,
coordinates and timestamps were replaced with fake values while the block
structure, names, types and hidden flags were kept.
