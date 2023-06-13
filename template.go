package main

const homeTmplStr = `
	<!DOCTYPE html>
	<html>
		<head>
			<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/picnic">
			<style>
				form {
					padding: 10em;
				}

				input {
					margin-bottom: 5px;
				}
			</style>
		</head>
		<body>
			<form method="POST" action="/" class="flex center">
				<input type="text" name="url" placeholder="url"></input>					
				<input type="text" name="description" placeholder="description"></input>
				<input type="text" name="time_delay" placeholder="time delay"></input>
				<input type="submit" class="button" value="Submit"></input>
			</form>
		</body>
	</html>
`
