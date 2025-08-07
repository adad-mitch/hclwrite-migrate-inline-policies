# Migrate Deprecated `inline_policy` blocks with HCLWrite

This is a quick script to migrate deprecated `inline_policy` blocks in Terraform configurations to the `aws_iam_role_policy` resource format using HCLWrite. It also serves as a nice little example of how to use the library, and was a good bit of learning for me, too, since I'd never used it before. I doubt I'll be supporting this going forward, but you're free to grab it, rip it apart, tweak it to your use case. Theoretically, it should be able to accommodate similar use cases (i.e., where the provider has decoupled a sub-block into its own resource) with minimal adjustments.

All you should have to do is point the `root` variable to the root path of your Terraform codebase and run the script. It'll walk through all files recursively and make the changes.

**Make sure that you have a backup of your Terraform files before running this, as it will modify them in place.**
