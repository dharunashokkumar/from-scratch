resource "aws_security_group" "alb" {
  name        = "shop-alb-sg"
  description = "shop ALB: HTTPS and HTTP from the internet"
  vpc_id      = aws_vpc.main.id
  ingress {
    description = "HTTPS from anywhere"
    from_port   = 443
    to_port     = 443
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
  ingress {
    description = "HTTP from anywhere (redirected to HTTPS)"
    from_port   = 80
    to_port     = 80
    protocol    = "tcp"
    cidr_blocks = ["0.0.0.0/0"]
  }
  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
  tags = merge(local.tags, { Name = "shop-alb-sg" })
}

resource "aws_security_group" "app" {
  name        = "shop-app-sg"
  description = "shop app servers: 8080 only from the ALB"
  vpc_id      = aws_vpc.main.id
  ingress {
    description     = "app port from the ALB only"
    from_port       = 8080
    to_port         = 8080
    protocol        = "tcp"
    security_groups = [aws_security_group.alb.id]
  }
  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
  tags = merge(local.tags, { Name = "shop-app-sg" })
}

resource "aws_security_group" "db" {
  name        = "shop-db-sg"
  description = "shop Postgres: 5432 only from the app servers"
  vpc_id      = aws_vpc.main.id
  ingress {
    description     = "Postgres from the app tier only"
    from_port       = 5432
    to_port         = 5432
    protocol        = "tcp"
    security_groups = [aws_security_group.app.id]
  }
  tags = merge(local.tags, { Name = "shop-db-sg" })
}
