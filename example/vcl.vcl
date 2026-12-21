vcl 4.1;

acl purge_ip {
    "127.0.0.1";
    "192.0.2.0"/24;
}

backend origin {
    .host = "example.org";
    .probe = {
        .url = "/health";
        .interval = 5s;
    }
}

sub vcl_recv {
    if (req.method == "PURGE" && client.ip !~ purge_ip) {
        return (synth(403, "Forbidden"));
    }
}
