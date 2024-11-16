package robot_test

import (
	"context"
	"encoding/json"
	"fmt"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/composer/robot"
	robot2 "jwz_easy/app/api/internal/job/robot"
	"testing"
)

func TestRobotJob_Handle(t *testing.T) {
	payload := robot2.RobotPayload{
		Msg: robot.Msg{
			Type:    robot.MsgTypeText,
			Content: "hello world",
			Mode:    robot.ModeHtml,
		},
	}
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	ctx := context.TODO()
	j := robot2.NewIRobotJob()
	err = j.Exec(ctx, data)
	if err != nil {
		panic(err)
	}
}

func TestRobotJob_Handle2(t *testing.T) {
	ctx := context.TODO()
	q := queue.NewQueue()
	for i := 0; i < 30; i++ {
		payload := robot2.RobotPayload{
			Msg: robot.Msg{
				Type:    robot.MsgTypeText,
				Content: fmt.Sprintf("hello world %d", i),
				Mode:    robot.ModeHtml,
			},
		}
		err := q.SendJob(ctx, robot2.RobotJobName, payload)
		if err != nil {
			panic(err)
		}
	}
	//err = q.SendDelayJob(ctx, job.RobotJobName, payload, 4*time.Second)
	//if err != nil {
	//	panic(err)
	//}
}
