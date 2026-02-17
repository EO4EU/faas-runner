ARG TEMPLATE_IMAGE=python:3.11-slim-trixie
ARG BASE_IMAGE=dummy
FROM $BASE_IMAGE AS base_image
ARG TEMPLATE_IMAGE
FROM $TEMPLATE_IMAGE

ARG BASE_EXE

WORKDIR /home/app

COPY --from=base_image /build/bin/$BASE_EXE /bin/faas-runner
COPY build/doas.conf /etc/doas.conf

# User for running the runner
RUN groupadd -r app &&\
    useradd -r app -g app &&\
    mkdir -p /home/app &&\
    chown -R app:app /home/app


# User for running the scripts
RUN groupadd -r user &&\
    useradd -r user -g user &&\
    mkdir -p /home/user /home/user/run &&\
    chown -R user:user /home/user &&\
    chmod -R 0777 /home/user


RUN apt-get update &&\
    apt-get install -y doas libexpat1 &&\
    chown -c root:root /etc/doas.conf &&\
    chmod -c 0400 /etc/doas.conf

CMD ["/bin/faas-runner"]
