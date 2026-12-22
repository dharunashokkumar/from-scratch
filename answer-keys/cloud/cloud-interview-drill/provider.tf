provider "aws" {
  region                      = "ap-south-1"
  # Lab only: the fake AWS has no real login. Real projects drop these 4 lines.
  skip_credentials_validation = true
  skip_requesting_account_id  = true
  skip_metadata_api_check     = true
  s3_use_path_style           = true
}
