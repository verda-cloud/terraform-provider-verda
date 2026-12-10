# Integration test: Startup Script resource
# This test follows the documentation examples exactly

# Changed via -var on the command line to verify that modifying the script
# plans a replacement (the Verda API cannot update startup scripts in place).
variable "startup_script_message" {
  description = "Message echoed at the end of the startup script"
  type        = string
  default     = "Docker installation completed"
}

resource "verda_startup_script" "test" {
  name   = "integration-test-docker-setup"
  script = <<-EOF
    #!/bin/bash
    set -e

    # Update system
    apt-get update
    apt-get upgrade -y

    # Install Docker
    curl -fsSL https://get.docker.com -o get-docker.sh
    sh get-docker.sh

    # Add ubuntu user to docker group
    usermod -aG docker ubuntu

    echo "${var.startup_script_message}"
  EOF
}

# Output startup script information for verification
output "startup_script_id" {
  value = verda_startup_script.test.id
}

output "startup_script_name" {
  value = verda_startup_script.test.name
}
