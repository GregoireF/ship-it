### Security

- The check-title action verifies the build provenance of the ship archive it downloads by default, on top of its checksum. Set `verify-attestation: "false"` to keep only the checksum (#197).
