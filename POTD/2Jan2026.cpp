class Solution {
public:
    int secondHighest(string s) {

        int fst = -1;
        int snd = -1;

        for (char c : s) {

            if (c >= '0' && c <= '9') {

                int dig = c - '0';

                if (dig > fst) {

                    snd = fst;
                    fst = dig;
                }
                else if (dig < fst && dig > snd) {

                    snd = dig;
                }
            }
        }

        return snd;
    }
};
