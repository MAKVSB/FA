rule custom_executable_string_detector {
    meta:
        author = "Daniel Makvoský"
        date = "2025-11-23"
        description = "My written test file"
        reference = "Internal Custom Detection"
        severity = "High"
    strings:
        $custom_tag = "##MY_CUST" ascii wide
    condition:
        uint16(0) == 0x5a4d and $custom_tag
}
