# The worker's only way out (platform-plan step 4): a forward proxy that denies every host but the
# code hosts' — GitHub's, GitLab's, Bitbucket's — and Anthropic's API (`allowed`). The worker's
# network has no route to the internet; this container is on that network and on one that has a route.
FROM alpine:3.22
RUN apk add --no-cache tinyproxy
COPY tinyproxy.conf /etc/tinyproxy/tinyproxy.conf
COPY allowed /etc/tinyproxy/allowed
USER tinyproxy
EXPOSE 8888
CMD ["tinyproxy", "-d", "-c", "/etc/tinyproxy/tinyproxy.conf"]
