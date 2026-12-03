# Minimal image whose only job is to carry the binary into other pipelines:
#   COPY --from=bytebunker/cli:1 /bytebunker /usr/local/bin/bytebunker
FROM scratch
COPY LICENSE NOTICE /
COPY bytebunker /bytebunker
ENTRYPOINT ["/bytebunker"]
