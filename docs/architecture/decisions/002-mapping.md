# ADR 002 — List first, opt-in Leaflet map

Leaflet is used for the initial raster map rather than MapLibre: it is sufficient for public point locations, loads lazily, and avoids a vector-style service dependency. The tile source is localized in one component so it can be replaced. It is not an unlimited free commercial capacity commitment.

No public geocoder is queried by autocomplete. City search uses our own stored records. Browser coordinates are requested only through an explicit action and are not recorded as identifiable search history. Maps and tiles are not cached for offline download. OSM attribution stays visible. High-volume deployment requires a licensed sustainable tile configuration.
