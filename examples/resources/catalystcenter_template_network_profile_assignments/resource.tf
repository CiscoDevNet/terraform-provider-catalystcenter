resource "catalystcenter_template_network_profile_assignments" "example" {
  template_id = "75b0f85a-8157-4db3-ae2d-9807c893319a"
  network_profiles = [
    {
      id = "ff19242d-9989-434c-beee-92b16b6b30a3"
    }
  ]
}
