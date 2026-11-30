FROM alpine:3.21 AS build

RUN apk add --no-cache bash alpine-sdk util-linux file autoconf automake libtool \
    eudev-dev gettext-dev linux-headers meson cmake clang musl-dev

COPY zlib /src/zlib
WORKDIR /src/zlib
RUN CFLAGS="-O2 -fPIC" ./configure --static && make -j"$(nproc)" && make install

COPY zstd /src/zstd
RUN cmake -S /src/zstd/build/cmake -B /tmp/zstd-build \
      -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_LIBDIR=lib -DCMAKE_POSITION_INDEPENDENT_CODE=ON \
      -DZSTD_BUILD_SHARED=OFF -DZSTD_BUILD_PROGRAMS=OFF && \
    cmake --build /tmp/zstd-build -j "$(nproc)" && cmake --install /tmp/zstd-build

COPY mimalloc /src/mimalloc
RUN cmake -S /src/mimalloc -B /tmp/mimalloc-build \
      -DCMAKE_BUILD_TYPE=Release -DMI_INSTALL_TOPLEVEL=ON \
      -DMI_BUILD_SHARED=OFF -DMI_BUILD_OBJECT=OFF -DMI_BUILD_TESTS=OFF && \
    cmake --build /tmp/mimalloc-build -j "$(nproc)" && cmake --install /tmp/mimalloc-build

COPY libfuse /src/libfuse
WORKDIR /src/libfuse
RUN meson setup --prefix=/usr --default-library=static /tmp/libfuse-build && \
    ninja -C /tmp/libfuse-build install

COPY squashfuse /src/squashfuse
WORKDIR /src/squashfuse
RUN ./autogen.sh && \
    CFLAGS="-ffunction-sections -fdata-sections -Os" LDFLAGS="-static" ./configure && \
    make -j"$(nproc)" && make install && install -m 644 ./*.h /usr/local/include/squashfuse/

COPY type2-runtime /src/type2-runtime
WORKDIR /src/type2-runtime
RUN bash scripts/build-runtime.sh

FROM scratch
COPY --from=build /src/type2-runtime/out/runtime-x86_64 /
