# Sources

`bin/countries.bin.gz` is generated from Natural Earth 1:50m Admin 0 – Countries,
version 5.1.2 (public domain):

https://raw.githubusercontent.com/nvkelso/natural-earth-vector/v5.1.2/geojson/ne_50m_admin_0_countries.geojson

SHA-256 of that file:

```
3e458fc036ad0a66411f2c1e6cac49c5d7bfb81cb1123bc513b22511a2b7fdeb  ne_50m_admin_0_countries.geojson
```

Rebuild:

```sh
go run sources/generate.go ne_50m_admin_0_countries.geojson bin/countries.bin.gz
```

Countries come by `ISO_A2_EH`. Somaliland is counted as `SO` and Northern Cyprus
as `CY`; features without a two-letter code, such as Siachen Glacier, are skipped.
