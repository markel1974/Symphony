/*
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *  http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package system

import (
	"github.com/markel1974/symphony/src/kernel/interfaces"
	"github.com/markel1974/symphony/src/kernel/process"
)

func CreateQuit() interfaces.ICommand {
	run := func(task interfaces.IUserProcess, args []string) error {
		task.SetQuit()
		return nil
	}
	root := process.NewCommand("quit", interfaces.CommandTypeFile, []string{"quit"}, false, run)
	root.SetHelp("Quit application", "Quit application")

	return root
}
