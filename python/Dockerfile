# Use an official Python runtime as a parent image
# python:3.9-slim is a good choice for smaller image size
FROM python:3.9-slim

# Set the working directory in the container
WORKDIR /app

# Copy the requirements file into the container at /app
COPY requirements.txt .

# Install any dependencies specified in requirements.txt
# The '--no-cache-dir' flag reduces the image size by not storing cache.
RUN pip install --no-cache-dir -r requirements.txt

# Copy the rest of the application's source code into the container
COPY . .

# Expose the port the app runs on (e.g., 5000 for Flask)
EXPOSE 5000

# Define the command to run the application
# This uses Gunicorn, a production-grade WSGI server, which is better than app.run()
CMD ["gunicorn", "--bind", "0.0.0.0:5000", "app:app"]