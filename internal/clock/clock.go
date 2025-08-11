package clock

import "time"

type Clock struct {
	loc *time.Location
}

func New(loc string) (*Clock, error) {
	location, err := time.LoadLocation(loc)
	if err != nil {
		return nil, err
	}
	return &Clock{
		loc: location,
	}, nil
}

func (c *Clock) Now() time.Time {
	return time.Now().In(c.loc)
}

func (c *Clock) Location() *time.Location {
	return c.loc
}
