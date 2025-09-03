from flask import Flask, request, jsonify
import PyPDF2
import docx

app = Flask(__name__)

@app.route('/extract_text', methods=['POST'])
def extract_text():
    # Check if a file was sent in the request
    if 'file' not in request.files:
        return jsonify({"error": "No file part in the request"}), 400

    file = request.files['file']

    if file.filename == '':
        return jsonify({"error": "No selected file"}), 400

    if file:
        try:
            filename = file.filename
            text = ""

            # Check file extension and use the appropriate library
            if filename.endswith('.pdf'):
                pdf_reader = PyPDF2.PdfReader(file)
                for page_num in range(len(pdf_reader.pages)):
                    text += pdf_reader.pages[page_num].extract_text() or ""
            elif filename.endswith('.docx'):
                doc = docx.Document(file)
                for para in doc.paragraphs:
                    text += para.text + "\n"
            else:
                return jsonify({"error": "Unsupported file type"}), 415

            return jsonify({"extracted_text": text})

        except Exception as e:
            return jsonify({"error": str(e)}), 500

if __name__ == '__main__':
    # This is for local development. For production, use a WSGI server like Gunicorn.
    app.run(host='0.0.0.0', port=5000)