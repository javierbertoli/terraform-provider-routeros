resource "routeros_ip_ssh_known_hosts" "test" {
  host = "192.0.2.10"
  key  = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEScsvZ0uMwvprck0sdKC4u1QVq9G/EbfZ88GIWUJkcH"
}
