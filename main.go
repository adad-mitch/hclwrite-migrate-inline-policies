package main

import (
  "fmt"
  "io/ioutil"
  "log"
  "os"
  "path/filepath"
  "strings"

  "github.com/hashicorp/hcl/v2"
  "github.com/hashicorp/hcl/v2/hclwrite"
)

func main() {
  root := "my/terraform/root/dir" // Change this to your Terraform repository root directory

  // Walk through the repository recursively
  err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
    if err != nil {
      return err
    }

    // Process the file if it's a Terraform file
    if !info.IsDir() && strings.HasSuffix(path, ".tf") {
      fmt.Printf("Processing: %s\n", path)
      processFile(path)
    }

    return nil
  })

  if err != nil {
    log.Fatalf("Error walking the path: %v\n", err)
  }
}

func processFile(path string) {
  src, err := ioutil.ReadFile(path)
  if err != nil {
    log.Printf("Error reading %s: %v\n", path, err)
    return
  }

  // Parse Terraform
  file, diag := hclwrite.ParseConfig(src, path, hcl.Pos{Line: 1, Column: 1})
  if diag.HasErrors() {
    log.Printf("Parse errors in %s: %v\n", path, diag.Errs())
    return
  }
  body := file.Body()

  blocks := body.Blocks()
  var newPolicyBlocks []*hclwrite.Block

  // Search through all blocks within the file being processed
  for _, block := range blocks {

    // Search for `aws_iam_role` resources
    if block.Type() == "resource" && len(block.Labels()) == 2 && block.Labels()[0] == "aws_iam_role" {
      roleName := block.Labels()[1]
      roleBody := block.Body()

      var blocksToRemove []*hclwrite.Block

      // Look for `inline_policy`` blocks within the `aws_iam_role` resource
      for _, subBlock := range roleBody.Blocks() {
        if subBlock.Type() == "inline_policy" {
          policyNameAttr := subBlock.Body().GetAttribute("name")
          policyBodyAttr := subBlock.Body().GetAttribute("policy")

          // This should never be the case, since validation wouldn't pass, but useful to have anyway
          if policyNameAttr == nil || policyBodyAttr == nil {
            fmt.Printf("Skipping inline_policy in %s due to missing name or policy\n", path)
            continue
          }

          // Build `aws_iam_role_policy` block
          // We want the resource name to be a portmanteau of the policy name and the resource name,
          // but stripped of hyphens and only using underscores, as per Terraform naming conventions
          policyName := strings.Trim(strings.ReplaceAll(string(policyNameAttr.Expr().BuildTokens(nil).Bytes()[:]), "\"", ""), " ")
          resourceName := strings.ReplaceAll(roleName+"_"+policyName, "-", "_")

          newBlock := hclwrite.NewBlock("resource", []string{"aws_iam_role_policy", resourceName})
          newBody := newBlock.Body()

          newBody.SetAttributeRaw("name", policyNameAttr.Expr().BuildTokens(nil))
          traversal := hcl.Traversal{
            hcl.TraverseRoot{Name: "aws_iam_role"},
            hcl.TraverseAttr{Name: roleName},
            hcl.TraverseAttr{Name: "name"},
          }
          newBody.SetAttributeTraversal("role", traversal)
          newBody.SetAttributeRaw("policy", policyBodyAttr.Expr().BuildTokens(nil))

          newPolicyBlocks = append(newPolicyBlocks, newBlock)
          blocksToRemove = append(blocksToRemove, subBlock)
        }
      }

      // Remove the `inline_policy` blocks (they've all been converted into `aws_iam_role_policy`
      // resources and are stored in memory at this point - they'll be added into the files after this)
      for _, b := range blocksToRemove {
        roleBody.RemoveBlock(b)
      }
    }
  }

  // Append the new `aws_iam_role_policy` resources at the end
  for _, b := range newPolicyBlocks {
    body.AppendNewline()
    body.AppendBlock(b)
  }

  // Write back to the same file
  err = ioutil.WriteFile(path, file.Bytes(), 0644)
  if err != nil {
    log.Printf("Error writing %s: %v\n", path, err)
    return
  }

  fmt.Printf("Updated: %s\n", path)
}
