package db

import "errors"

var ErrSkillNotFound = errors.New("skill not found")
var ErrStoryNotFound = errors.New("story not found")
var ErrAddTimeDtoMalformed = errors.New("add time dto should provide skill id or skill name")
var ErrSkillAlreadyExists = errors.New("skill already exists")
