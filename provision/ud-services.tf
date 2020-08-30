resource "digitalocean_droplet" "ud-services" {
  image              = "ubuntu-18-04-x64"
  name               = "ud-services"
  region             = "nyc1"
  size               = "s-1vcpu-2gb"
  private_networking = true
  ssh_keys = [
    data.digitalocean_ssh_key.clivern.id
  ]

  connection {
    host        = self.ipv4_address
    user        = "root"
    type        = "ssh"
    private_key = file(var.pvt_key)
    timeout     = "2m"
  }

  provisioner "remote-exec" {
    inline = [
      "curl -s https://download.newrelic.com/infrastructure_agent/gpg/newrelic-infra.gpg | sudo apt-key add -",
      "echo \"license_key: 3ed88efce4b338cae7319c8686510c4d1c09NRAL\" | sudo tee -a /etc/newrelic-infra.yml",
      "printf \"deb [arch=amd64] https://download.newrelic.com/infrastructure_agent/linux/apt bionic main\" | sudo tee -a /etc/apt/sources.list.d/newrelic-infra.list",
      "sudo apt-get update",
      "sudo apt-get install newrelic-infra -y"
    ]
  }
}
