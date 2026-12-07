---
page_title: "threexui_xray_reverse Resource - 3x-ui"
subcategory: "Xray Settings"
description: |-
  Manages Xray reverse proxy configuration in the 3x-ui panel.
---

# threexui_xray_reverse (Resource)

Manages the reverse proxy section of the Xray template configuration. Uses a **set path** strategy -- the provided configuration completely replaces the `reverse` key in the Xray template.

This is a singleton resource. Deleting this resource only removes it from Terraform state; it does not reset the reverse proxy configuration.

> **Compatibility note:** 3x-ui v2.9.4 removed the legacy reverse settings UI page. Keep this resource for legacy panels and existing Xray template imports. For v2.9.4+ VLESS reverse configuration, prefer `reverse_tag` on `threexui_inbound_client` and `threexui_xray_outbounds.vless_settings`. Do not apply this resource to 3x-ui v3.12.0 or later: its bundled Xray-core v26.11.9 removed the legacy reverse feature, so the core stops until the `reverse` section is removed from the template. The provider refuses to create or update the resource on Xray-core v26.11.9 or later. If the core version stays unknown for 30 seconds (a core that is still restarting), Create and Update fail without writing.

## Example Usage

```hcl
resource "threexui_xray_reverse" "config" {
  bridge {
    tag    = "bridge"
    domain = "test.example.com"
  }

  portal {
    tag    = "portal"
    domain = "test.example.com"
  }
}
```

## Argument Reference

### bridge (Block, Optional, List)

- `tag` (String, Required) - Bridge tag name.
- `domain` (String, Required) - Bridge domain.

### portal (Block, Optional, List)

- `tag` (String, Required) - Portal tag name.
- `domain` (String, Required) - Portal domain.

## Attribute Reference

- `id` - The resource identifier (`xray_reverse`).

## Import

```shell
terraform import threexui_xray_reverse.config xray_reverse
```
