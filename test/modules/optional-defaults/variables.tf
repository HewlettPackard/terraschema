# Copyright 2024 Hewlett Packard Enterprise Development LP

variable "cfg" {
  type = object({
    name    = string
    flag    = optional(bool, true)
    label   = optional(string, "x")
    port    = optional(number, 8080)
    list    = optional(list(string), ["a", "b"])
    set     = optional(set(number), [1, 2])
    tuple   = optional(tuple([string, number]), ["a", 1])
    obj     = optional(object({ a = string }), { a = "v" })
    map     = optional(map(number), { k = 1 })
    nothing = optional(string)
    nulled  = optional(string, null)
    nested  = optional(object({
      inner = optional(number, 5)
    }), {})
    items = optional(list(object({
      id = optional(string, "none")
    })), [])
    pair = optional(tuple([object({ z = optional(bool, false) })]), [{ z = true }])
  })
}

variable "nullable_cfg" {
  type     = object({ n = optional(number, 3) })
  nullable = true
}
