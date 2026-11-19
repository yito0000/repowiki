variable "instance_count" {
  default = 1
}

variable "instance_type" {
  default = "t3.micro"
}

variable "enable_waf" {
  default = false
}

resource "aws_subnet" "a" {
  vpc_id     = aws_vpc.main.id
  cidr_block = "10.0.1.0/24"
}

resource "aws_instance" "app" {
  count         = var.instance_count
  subnet_id     = aws_subnet.a.id
  instance_type = var.instance_type
  ami           = data.aws_ami.ubuntu.id
}

resource "aws_wafv2_web_acl" "main" {
  count = var.enable_waf ? 1 : 0
  name  = "waf"
}

data "aws_ami" "ubuntu" {
  most_recent = true
}

module "vpc" {
  source  = "terraform-aws-modules/vpc/aws"
  version = "5.0.0"
}

module "net" {
  source = "./modules/net"
}
